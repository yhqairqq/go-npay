package profitsharing

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ValidateItem struct {
	Type    string `json:"type"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type ValidateResult struct {
	Passed bool           `json:"passed"`
	Items  []ValidateItem `json:"items"`
}

type PublishValidator struct {
	db *gorm.DB
}

func NewPublishValidator(db *gorm.DB) *PublishValidator {
	return &PublishValidator{db: db}
}

func (v *PublishValidator) Validate(ctx context.Context, ruleSetID uint) (*ValidateResult, error) {
	var rs model.PsRuleSet
	if err := v.db.WithContext(ctx).First(&rs, ruleSetID).Error; err != nil {
		return nil, err
	}
	return v.validateRuleSet(ctx, rs)
}

func (v *PublishValidator) validateRuleSet(ctx context.Context, rs model.PsRuleSet) (*ValidateResult, error) {
	var items []ValidateItem

	var allocations []model.PsRuleAllocation
	v.db.WithContext(ctx).Where("rule_set_id = ?", rs.ID).Order("seq_no").Find(&allocations)

	// PERCENT_SUM: 非 REMAINDER 的比例之和不超过上限
	percentSum := decimal.Zero
	hasRemainder := false
	for _, a := range allocations {
		if strings.EqualFold(a.AllocType, "REMAINDER") {
			hasRemainder = true
			continue
		}
		if strings.EqualFold(a.AllocType, "PERCENT") || (strings.EqualFold(a.AllocType, "TIERED") && !a.CalcValue.IsZero()) {
			percentSum = percentSum.Add(a.CalcValue)
		}
	}
	limit := rs.PercentSumLimit
	if limit.IsZero() {
		limit = decimal.NewFromInt(100)
	}
	passed := !percentSum.GreaterThan(limit)
	msg := fmt.Sprintf("分账比例合计 %.4f%%，上限 %.2f%%", percentSum.InexactFloat64(), limit.InexactFloat64())
	if hasRemainder {
		msg += "（含 REMAINDER 行）"
	}
	items = append(items, ValidateItem{Type: "PERCENT_SUM", Passed: passed, Message: msg})

	// CAP_FLOOR: 封顶 >= 保底
	capFloorOK := true
	capFloorMsg := "封顶保底校验通过"
	for _, a := range allocations {
		if !a.CapPerOrder.IsZero() && !a.FloorPerOrder.IsZero() && a.CapPerOrder.LessThan(a.FloorPerOrder) {
			capFloorOK = false
			capFloorMsg = fmt.Sprintf("分账行 seq=%d 封顶小于保底", a.SeqNo)
			break
		}
	}
	var deductions []model.PsRuleDeduction
	v.db.WithContext(ctx).Where("rule_set_id = ?", rs.ID).Find(&deductions)
	for _, d := range deductions {
		if !d.CapPerOrder.IsZero() && !d.FloorPerOrder.IsZero() && d.CapPerOrder.LessThan(d.FloorPerOrder) {
			capFloorOK = false
			capFloorMsg = fmt.Sprintf("扣项 seq=%d 封顶小于保底", d.SeqNo)
			break
		}
	}
	items = append(items, ValidateItem{Type: "CAP_FLOOR", Passed: capFloorOK, Message: capFloorMsg})

	// TIER_GAP: 阶梯区间不重叠、无空洞（同 allocation 内）
	tierOK, tierMsg := v.validateTiers(ctx, rs.ID)
	items = append(items, ValidateItem{Type: "TIER_GAP", Passed: tierOK, Message: tierMsg})

	// ROUTE_CONFLICT: 与同 book 已发布规则路由冲突
	routeOK, routeMsg := v.validateRouteConflict(ctx, rs)
	items = append(items, ValidateItem{Type: "ROUTE_CONFLICT", Passed: routeOK, Message: routeMsg})

	// 至少一条分账行
	allocOK := len(allocations) > 0
	items = append(items, ValidateItem{
		Type: "ALLOC_EXISTS", Passed: allocOK,
		Message: map[bool]string{true: "存在分账配置行", false: "至少配置一条分账行"}[allocOK],
	})

	allPassed := true
	for _, it := range items {
		if !it.Passed {
			allPassed = false
		}
	}
	return &ValidateResult{Passed: allPassed, Items: items}, nil
}

func (v *PublishValidator) validateTiers(ctx context.Context, ruleSetID uint) (bool, string) {
	var tiers []model.PsRuleTier
	v.db.WithContext(ctx).Where("rule_set_id = ? AND status = 'ACTIVE'", ruleSetID).
		Order("allocation_id, seq_no").Find(&tiers)
	if len(tiers) == 0 {
		return true, "无阶梯配置"
	}

	byAlloc := map[uint][]model.PsRuleTier{}
	for _, t := range tiers {
		key := uint(0)
		if t.AllocationID != nil {
			key = *t.AllocationID
		}
		byAlloc[key] = append(byAlloc[key], t)
	}

	for allocID, list := range byAlloc {
		sort.Slice(list, func(i, j int) bool {
			return list[i].AmountMin.LessThan(list[j].AmountMin)
		})
		for i := 0; i < len(list)-1; i++ {
			cur, next := list[i], list[i+1]
			if cur.AmountMax == nil {
				return false, fmt.Sprintf("阶梯 alloc=%d 区间 %d 无上限但与后续区间重叠", allocID, i+1)
			}
			if next.AmountMin.LessThanOrEqual(*cur.AmountMax) {
				return false, fmt.Sprintf("阶梯 alloc=%d 区间 %d 与 %d 重叠", allocID, i+1, i+2)
			}
		}
	}
	return true, "阶梯区间校验通过"
}

func (v *PublishValidator) validateRouteConflict(ctx context.Context, rs model.PsRuleSet) (bool, string) {
	var myRoutes []model.PsRuleRoute
	v.db.WithContext(ctx).Where("rule_set_id = ? AND status = 'ACTIVE'", rs.ID).Find(&myRoutes)

	var others []model.PsRuleSet
	v.db.WithContext(ctx).Where("book_id = ? AND status = 'PUBLISHED' AND id != ?", rs.BookID, rs.ID).Find(&others)

	for _, other := range others {
		if rs.EffectiveTo != nil && other.EffectiveFrom.After(*rs.EffectiveTo) {
			continue
		}
		if other.EffectiveTo != nil && rs.EffectiveFrom.After(*other.EffectiveTo) {
			continue
		}
		var otherRoutes []model.PsRuleRoute
		v.db.WithContext(ctx).Where("rule_set_id = ? AND status = 'ACTIVE'", other.ID).Find(&otherRoutes)

		if len(myRoutes) == 0 && len(otherRoutes) == 0 {
			return false, fmt.Sprintf("与已发布规则 %s(v%d) 均为默认路由，可能冲突", other.RuleSetCode, other.VersionNo)
		}
		for _, mr := range myRoutes {
			for _, or := range otherRoutes {
				if routesOverlap(mr, or) {
					return false, fmt.Sprintf("路由与已发布规则 %s 冲突(merchant=%v,channel=%s)",
						other.RuleSetCode, or.MerchantID, or.ChannelCode)
				}
			}
		}
	}
	return true, "路由冲突校验通过"
}

func routesOverlap(a, b model.PsRuleRoute) bool {
	if !dimOverlap(a.MerchantID, b.MerchantID) {
		return false
	}
	if !strDimOverlap(a.ProductType, b.ProductType) {
		return false
	}
	if !strDimOverlap(a.ChannelCode, b.ChannelCode) {
		return false
	}
	if !strDimOverlap(a.ActivityID, b.ActivityID) {
		return false
	}
	return strDimOverlap(a.RegionCode, b.RegionCode)
}

func dimOverlap(a, b *uint) bool {
	if a == nil || *a == 0 || b == nil || *b == 0 {
		return true
	}
	return *a == *b
}

func strDimOverlap(a, b string) bool {
	if a == "" || b == "" {
		return true
	}
	return a == b
}

func (v *PublishValidator) saveLogs(ctx context.Context, ruleSetID uint, items []ValidateItem) {
	for _, it := range items {
		v.db.WithContext(ctx).Create(&model.PsRuleValidateLog{
			RuleSetID: ruleSetID, ValidateType: it.Type,
			Passed: it.Passed, Message: it.Message,
		})
	}
}

func (s *Service) ValidateRuleSet(ctx context.Context, id uint) (*ValidateResult, error) {
	return NewPublishValidator(s.db).Validate(ctx, id)
}

func (s *Service) PublishRuleSet(ctx context.Context, id uint) (*model.PsRuleSet, error) {
	validator := NewPublishValidator(s.db)
	result, err := validator.Validate(ctx, id)
	if err != nil {
		return nil, err
	}
	validator.saveLogs(ctx, id, result.Items)
	if !result.Passed {
		return nil, common.NewBizError(400, "规则发布校验未通过")
	}

	var rs model.PsRuleSet
	if err := s.db.WithContext(ctx).First(&rs, id).Error; err != nil {
		return nil, err
	}
	if rs.Status != "DRAFT" {
		return nil, common.NewBizError(400, "仅 DRAFT 状态可发布")
	}
	now := timeNow()
	rs.Status = "PUBLISHED"
	rs.PublishedAt = &now
	if err := s.db.WithContext(ctx).Save(&rs).Error; err != nil {
		return nil, err
	}
	return &rs, nil
}

// timeNow extracted for testability
var timeNow = func() time.Time { return time.Now() }
