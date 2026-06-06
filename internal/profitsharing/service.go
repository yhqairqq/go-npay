package profitsharing

import (
	"context"
	"sort"
	"strings"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SplitContext struct {
	BookID            uint
	MerchantID        uint
	BizNo             string
	PayOrderNo        string
	ProductType       string
	ChannelCode       string
	ActivityID        string
	RegionCode        string
	TxnAmount         decimal.Decimal
	OrderOriginAmount decimal.Decimal
	ChannelFeeAmount  decimal.Decimal
	BizTime           time.Time
	IdempotentKey     string
}

type SplitLineResult struct {
	Phase             string          `json:"phase"`
	SeqNo             int             `json:"seqNo"`
	PartyID           *uint           `json:"partyId"`
	DeductionCode     string          `json:"deductionCode,omitempty"`
	AllocType         string          `json:"allocType,omitempty"`
	CalcValueSnapshot decimal.Decimal `json:"calcValueSnapshot,omitempty"`
	TierType          string          `json:"tierType,omitempty"`
	TierMetric        decimal.Decimal `json:"tierMetric,omitempty"`
	Amount            decimal.Decimal `json:"amount"`
}

type SplitCalculateResult struct {
	RuleSetID          uint              `json:"ruleSetId"`
	BaseAmount         decimal.Decimal   `json:"baseAmount"`
	PoolAfterDeduction decimal.Decimal   `json:"poolAfterDeduction"`
	Lines              []SplitLineResult `json:"lines"`
	TailDiffAmount     decimal.Decimal   `json:"tailDiffAmount"`
	Balanced           bool              `json:"balanced"`
}

type splitPlan struct {
	RuleSet     model.PsRuleSet
	Deductions  []model.PsRuleDeduction
	Allocations []model.PsRuleAllocation
	Tiers       []model.PsRuleTier
	Subsidies   []model.PsRuleSubsidy
}

type Service struct {
	db         *gorm.DB
	publisher  MessagePublisher
	asyncSplit bool
	accounting AccountingPoster
	settler    AccountSettler
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) SetAccounting(poster AccountingPoster) {
	s.accounting = poster
}

func (s *Service) SetSettler(settler AccountSettler) {
	s.settler = settler
}

func (s *Service) Preview(ctx context.Context, req SplitContext) (*SplitCalculateResult, error) {
	plan, err := s.route(ctx, req)
	if err != nil {
		return nil, err
	}
	return s.calculate(ctx, req, plan, false)
}

func (s *Service) CalculateAndRecordVolume(ctx context.Context, req SplitContext) (*SplitCalculateResult, error) {
	plan, err := s.route(ctx, req)
	if err != nil {
		return nil, err
	}
	result, err := s.calculate(ctx, req, plan, true)
	if err != nil {
		return nil, err
	}
	s.recordVolume(ctx, req, plan)
	return result, nil
}

func (s *Service) route(ctx context.Context, req SplitContext) (*splitPlan, error) {
	bizTime := req.BizTime
	if bizTime.IsZero() {
		bizTime = time.Now()
	}
	var ruleSets []model.PsRuleSet
	if err := s.db.WithContext(ctx).Where("book_id = ? AND status = 'PUBLISHED'", req.BookID).
		Where("effective_from <= ? AND (effective_to IS NULL OR effective_to >= ?)", bizTime, bizTime).
		Find(&ruleSets).Error; err != nil {
		return nil, err
	}
	type candidate struct {
		rule       model.PsRuleSet
		route      model.PsRuleRoute
		specificity int
	}
	var candidates []candidate
	for _, rs := range ruleSets {
		var routes []model.PsRuleRoute
		s.db.WithContext(ctx).Where("rule_set_id = ?", rs.ID).Find(&routes)
		if len(routes) == 0 {
			candidates = append(candidates, candidate{rule: rs, specificity: 0})
			continue
		}
		for _, rt := range routes {
			if !matchDim(rt.MerchantID, req.MerchantID) ||
				!matchStrDim(rt.ProductType, req.ProductType) ||
				!matchStrDim(rt.ChannelCode, req.ChannelCode) ||
				!matchStrDim(rt.ActivityID, req.ActivityID) ||
				!matchStrDim(rt.RegionCode, req.RegionCode) {
				continue
			}
			spec := 0
			if rt.ProductType != "" {
				spec++
			}
			if rt.ChannelCode != "" {
				spec++
			}
			if rt.ActivityID != "" {
				spec++
			}
			if rt.RegionCode != "" {
				spec++
			}
			candidates = append(candidates, candidate{rule: rs, route: rt, specificity: spec})
		}
	}
	if len(candidates) == 0 {
		return nil, common.NewBizError(404, "无匹配分账规则")
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if levelOrd(a.rule.RuleLevel) != levelOrd(b.rule.RuleLevel) {
			return levelOrd(a.rule.RuleLevel) < levelOrd(b.rule.RuleLevel)
		}
		if a.route.MatchPriority != b.route.MatchPriority {
			return a.route.MatchPriority < b.route.MatchPriority
		}
		if a.rule.RoutePriority != b.rule.RoutePriority {
			return a.rule.RoutePriority < b.rule.RoutePriority
		}
		return a.specificity > b.specificity
	})
	best := candidates[0].rule
	plan := &splitPlan{RuleSet: best}
	s.db.WithContext(ctx).Where("rule_set_id = ?", best.ID).Order("seq_no asc").Find(&plan.Deductions)
	s.db.WithContext(ctx).Where("rule_set_id = ?", best.ID).Order("seq_no asc").Find(&plan.Allocations)
	var allocIDs []uint
	for _, a := range plan.Allocations {
		allocIDs = append(allocIDs, a.ID)
	}
	if len(allocIDs) > 0 {
		s.db.WithContext(ctx).Where("allocation_id IN ?", allocIDs).Order("seq_no asc").Find(&plan.Tiers)
	}
	s.db.WithContext(ctx).Where("rule_set_id = ? AND status = 'ACTIVE'", best.ID).Order("seq_no asc").Find(&plan.Subsidies)
	return plan, nil
}

func (s *Service) calculate(ctx context.Context, req SplitContext, plan *splitPlan, _ bool) (*SplitCalculateResult, error) {
	base := resolveBaseAmount(req, plan.RuleSet.BaseAmountType)
	pool := base
	var lines []SplitLineResult

	for _, d := range plan.Deductions {
		lineBase := base
		if d.BaseAmountType != "" {
			lineBase = resolveBaseAmount(req, d.BaseAmountType)
		}
		amt := calcLine(d.CalcType, d.CalcValue, lineBase, 2, "HALF_UP")
		amt = applyCapFloor(amt, d.CapPerOrder, d.FloorPerOrder)
		pool = pool.Sub(amt)
		var pid *uint
		if d.ReceiverPartyID > 0 {
			p := d.ReceiverPartyID
			pid = &p
		}
		lines = append(lines, SplitLineResult{
			Phase: "DEDUCTION", SeqNo: d.SeqNo, PartyID: pid,
			DeductionCode: d.DeductionCode, Amount: amt,
		})
	}
	poolAfterDeduction := pool

	var remainder *model.PsRuleAllocation
	for _, a := range plan.Allocations {
		if strings.EqualFold(a.AllocType, "REMAINDER") {
			remainder = &a
			continue
		}
		lineBase := base
		if a.PercentOfRemain {
			lineBase = pool
		}
		var amt decimal.Decimal
		var tierType string
		var tierMetric decimal.Decimal
		if strings.EqualFold(a.AllocType, "TIERED") {
			tier, err := s.resolveTier(ctx, req, a, plan.Tiers)
			if err != nil {
				return nil, err
			}
			amt = calcLine(tier.CalcType, tier.CalcValue, lineBase, a.PrecisionScale, a.PrecisionMode)
			tierType = tier.TierType
			tierMetric = tier.TierMetric
		} else {
			amt = calcAllocation(a, lineBase)
		}
		amt = applyCapFloor(amt, a.CapPerOrder, a.FloorPerOrder)
		pool = pool.Sub(amt)
		pid := a.PartyID
		lines = append(lines, SplitLineResult{
			Phase: "ALLOCATION", SeqNo: a.SeqNo, PartyID: &pid,
			AllocType: a.AllocType, CalcValueSnapshot: a.CalcValue,
			TierType: tierType, TierMetric: tierMetric, Amount: amt,
		})
	}
	if remainder != nil {
		remain := pool
		if remain.IsNegative() {
			remain = decimal.Zero
		}
		pid := remainder.PartyID
		lines = append(lines, SplitLineResult{
			Phase: "ALLOCATION", SeqNo: remainder.SeqNo, PartyID: &pid,
			AllocType: "REMAINDER", Amount: remain,
		})
		pool = decimal.Zero
	}

	// SUBSIDY phase (marketing subsidies after allocation)
	for _, sub := range plan.Subsidies {
		if sub.Status != "" && sub.Status != "ACTIVE" {
			continue
		}
		amt := decimal.Zero
		switch sub.BearerType {
		case "PLATFORM":
			if !sub.PlatformRatio.IsZero() {
				amt = base.Mul(sub.PlatformRatio).Div(decimal.NewFromInt(100)).Round(2)
			}
		case "MERCHANT":
			if !sub.MerchantRatio.IsZero() {
				amt = base.Mul(sub.MerchantRatio).Div(decimal.NewFromInt(100)).Round(2)
			}
		}
		if amt.IsZero() {
			continue
		}
		var pid *uint
		if sub.PlatformPartyID != nil {
			pid = sub.PlatformPartyID
		}
		lines = append(lines, SplitLineResult{
			Phase: "SUBSIDY", SeqNo: sub.SeqNo, PartyID: pid, Amount: amt,
		})
	}

	tail := decimal.Zero
	if pool.IsNegative() {
		tail = pool.Neg()
	} else if pool.GreaterThan(decimal.Zero) {
		tail = pool
	}

	sumLines := decimal.Zero
	for _, l := range lines {
		sumLines = sumLines.Add(l.Amount)
	}
	diff := base.Sub(sumLines).Sub(tail).Abs()
	balanced := diff.LessThanOrEqual(decimal.NewFromFloat(0.01))

	return &SplitCalculateResult{
		RuleSetID: plan.RuleSet.ID, BaseAmount: base,
		PoolAfterDeduction: poolAfterDeduction, Lines: lines,
		TailDiffAmount: tail, Balanced: balanced,
	}, nil
}

type tierMatch struct {
	TierType   string
	TierMetric decimal.Decimal
	CalcType   string
	CalcValue  decimal.Decimal
}

func (s *Service) resolveTier(ctx context.Context, req SplitContext, alloc model.PsRuleAllocation, tiers []model.PsRuleTier) (*tierMatch, error) {
	var metric decimal.Decimal
	for _, t := range tiers {
		if t.AllocationID != nil && *t.AllocationID != alloc.ID {
			continue
		}
		if t.Status != "" && t.Status != "ACTIVE" {
			continue
		}
		switch t.TierType {
		case "ORDER_AMOUNT":
			metric = req.TxnAmount
		case "MONTHLY_CUMULATIVE":
			metric = s.getMonthlyVolume(ctx, req, alloc.PartyID, "amount")
		case "MONTHLY_ORDER_COUNT":
			metric = s.getMonthlyVolume(ctx, req, alloc.PartyID, "count")
		default:
			metric = req.TxnAmount
		}
		if metric.GreaterThanOrEqual(t.AmountMin) {
			if t.AmountMax == nil || metric.LessThanOrEqual(*t.AmountMax) {
				return &tierMatch{
					TierType: t.TierType, TierMetric: metric,
					CalcType: t.CalcType, CalcValue: t.CalcValue,
				}, nil
			}
		}
	}
	return nil, common.NewBizError(400, "无匹配分润档位")
}

func (s *Service) getMonthlyVolume(ctx context.Context, req SplitContext, partyID uint, kind string) decimal.Decimal {
	month := req.BizTime.Format("2006-01")
	var vol model.PsMonthlyVolume
	err := s.db.WithContext(ctx).Where(
		"book_id = ? AND merchant_id = ? AND party_id = ? AND volume_month = ?",
		req.BookID, req.MerchantID, partyID, month,
	).First(&vol).Error
	if err != nil {
		return decimal.Zero
	}
	if kind == "count" {
		return decimal.NewFromInt(int64(vol.CumulativeOrderCount))
	}
	return vol.CumulativeAmount
}

func (s *Service) recordVolume(ctx context.Context, req SplitContext, plan *splitPlan) {
	month := req.BizTime.Format("2006-01")
	for _, a := range plan.Allocations {
		if !strings.EqualFold(a.AllocType, "TIERED") {
			continue
		}
		for _, t := range plan.Tiers {
			if t.AllocationID != nil && *t.AllocationID != a.ID {
				continue
			}
			partyID := a.PartyID
			var vol model.PsMonthlyVolume
			err := s.db.WithContext(ctx).Where(
				"book_id = ? AND merchant_id = ? AND party_id = ? AND volume_month = ?",
				req.BookID, req.MerchantID, partyID, month,
			).First(&vol).Error
			if err != nil {
				vol = model.PsMonthlyVolume{
					BookID: req.BookID, MerchantID: req.MerchantID,
					PartyID: &partyID, VolumeMonth: month,
				}
			}
			if t.TierType == "MONTHLY_CUMULATIVE" {
				vol.CumulativeAmount = vol.CumulativeAmount.Add(req.TxnAmount)
			}
			if t.TierType == "MONTHLY_ORDER_COUNT" {
				vol.CumulativeOrderCount++
			}
			s.db.WithContext(ctx).Save(&vol)
		}
	}
}

// --- Party & RuleSet CRUD ---

func (s *Service) ListParties(ctx context.Context, bookID uint) ([]model.PsParty, error) {
	var list []model.PsParty
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Find(&list).Error
	return list, err
}

func (s *Service) GetParty(ctx context.Context, id uint) (*model.PsParty, error) {
	var p model.PsParty
	if err := s.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) SaveParty(ctx context.Context, p *model.PsParty) error {
	if p.ID == 0 {
		return s.db.WithContext(ctx).Create(p).Error
	}
	return s.db.WithContext(ctx).Save(p).Error
}

func (s *Service) ListRuleSets(ctx context.Context, bookID uint) ([]model.PsRuleSet, error) {
	var list []model.PsRuleSet
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Find(&list).Error
	return list, err
}

func (s *Service) GetRuleSetDetail(ctx context.Context, id uint) (map[string]any, error) {
	var rs model.PsRuleSet
	if err := s.db.WithContext(ctx).First(&rs, id).Error; err != nil {
		return nil, err
	}
	var routes []model.PsRuleRoute
	var deductions []model.PsRuleDeduction
	var allocations []model.PsRuleAllocation
	var tiers []model.PsRuleTier
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Find(&routes)
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Order("seq_no").Find(&deductions)
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Order("seq_no").Find(&allocations)
	var allocIDs []uint
	for _, a := range allocations {
		allocIDs = append(allocIDs, a.ID)
	}
	if len(allocIDs) > 0 {
		s.db.WithContext(ctx).Where("allocation_id IN ?", allocIDs).Find(&tiers)
	}
	return map[string]any{
		"ruleSet": rs, "routes": routes, "deductions": deductions,
		"allocations": allocations, "tiers": tiers,
	}, nil
}

func (s *Service) SaveRuleSet(ctx context.Context, rs *model.PsRuleSet) error {
	if rs.Status == "" {
		rs.Status = "DRAFT"
	}
	if rs.ID == 0 {
		return s.db.WithContext(ctx).Create(rs).Error
	}
	var existing model.PsRuleSet
	if err := s.db.WithContext(ctx).First(&existing, rs.ID).Error; err != nil {
		return err
	}
	if existing.Status != "DRAFT" {
		return common.NewBizError(400, "仅 DRAFT 状态可修改")
	}
	return s.db.WithContext(ctx).Save(rs).Error
}

// helpers

func resolveBaseAmount(req SplitContext, baseType string) decimal.Decimal {
	switch baseType {
	case "ORDER_ORIGIN":
		if !req.OrderOriginAmount.IsZero() {
			return req.OrderOriginAmount
		}
		return req.TxnAmount
	case "NET_RECEIVED":
		return req.TxnAmount.Sub(req.ChannelFeeAmount)
	default:
		return req.TxnAmount
	}
}

func calcLine(calcType string, calcValue, base decimal.Decimal, scale int32, mode string) decimal.Decimal {
	if strings.EqualFold(calcType, "FIXED") {
		return calcValue
	}
	amt := base.Mul(calcValue).Div(decimal.NewFromInt(100))
	return roundDecimal(amt, scale, mode)
}

func calcAllocation(a model.PsRuleAllocation, base decimal.Decimal) decimal.Decimal {
	if strings.EqualFold(a.AllocType, "FIXED") {
		return a.CalcValue
	}
	return roundDecimal(base.Mul(a.CalcValue).Div(decimal.NewFromInt(100)), a.PrecisionScale, a.PrecisionMode)
}

func applyCapFloor(amt, cap, floor decimal.Decimal) decimal.Decimal {
	if !cap.IsZero() && amt.GreaterThan(cap) {
		return cap
	}
	if !floor.IsZero() && amt.LessThan(floor) {
		return floor
	}
	return amt
}

func roundDecimal(v decimal.Decimal, scale int32, mode string) decimal.Decimal {
	if scale <= 0 {
		scale = 2
	}
	switch strings.ToUpper(mode) {
	case "FLOOR":
		return v.RoundFloor(scale)
	case "CEILING":
		return v.RoundCeil(scale)
	default:
		return v.Round(scale)
	}
}

func matchDim(ruleVal *uint, actual uint) bool {
	if ruleVal == nil || *ruleVal == 0 {
		return true
	}
	return *ruleVal == actual
}

func matchStrDim(ruleVal, actual string) bool {
	if ruleVal == "" {
		return true
	}
	return ruleVal == actual
}

func levelOrd(level string) int {
	switch strings.ToUpper(level) {
	case "EXCLUSIVE":
		return 0
	case "ACTIVITY":
		return 1
	case "CHANNEL":
		return 2
	default:
		return 3
	}
}
