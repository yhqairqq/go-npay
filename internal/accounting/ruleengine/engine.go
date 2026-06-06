package ruleengine

import (
	"context"
	"strings"

	"gowork/internal/common"
	"gowork/internal/dto"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type PostingContext struct {
	BookID         uint
	SceneCode      string
	EventCode      string
	ChannelCode    string
	FundSource     string
	BizNo          string
	Amount         decimal.Decimal
	FeeAmount      decimal.Decimal
	Direction      string
	PayerAccountID *uint
	PayeeAccountID *uint
}

type CompiledEntry struct {
	LineNo      int             `json:"lineNo"`
	DcFlag      string          `json:"dcFlag"`
	SubjectID   uint            `json:"subjectId"`
	SubjectCode string          `json:"subjectCode"`
	AccountRole string          `json:"accountRole"`
	Amount      decimal.Decimal `json:"amount"`
	Summary     string          `json:"summary"`
}

type CompileResult struct {
	RuleID     uint            `json:"ruleId"`
	TemplateID uint            `json:"templateId"`
	Entries    []CompiledEntry `json:"entries"`
	TotalDebit decimal.Decimal `json:"totalDebit"`
	TotalCredit decimal.Decimal `json:"totalCredit"`
	Balanced   bool            `json:"balanced"`
}

type Engine struct {
	db *gorm.DB
}

func NewEngine(db *gorm.DB) *Engine {
	return &Engine{db: db}
}

func (e *Engine) MatchRule(ctx context.Context, pc PostingContext) (*model.AcctAccountingRule, error) {
	var rules []model.AcctAccountingRule
	eventCode := pc.EventCode
	if eventCode == "" {
		eventCode = "PAY_SUCCESS"
	}
	err := e.db.WithContext(ctx).
		Where("book_id = ? AND scene_code = ? AND event_code = ? AND status = 'ACTIVE'", pc.BookID, pc.SceneCode, eventCode).
		Order("priority asc").Find(&rules).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.ChannelCode != "" && r.ChannelCode != pc.ChannelCode {
			continue
		}
		if r.FundSource != "" && r.FundSource != pc.FundSource {
			continue
		}
		return &r, nil
	}
	return nil, common.ErrNotFound
}

func (e *Engine) Compile(ctx context.Context, rule *model.AcctAccountingRule, pc PostingContext) (*CompileResult, error) {
	var lines []model.AcctAccountingTemplateLine
	if err := e.db.WithContext(ctx).Where("template_id = ?", rule.TemplateID).Order("line_no").Find(&lines).Error; err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, common.NewBizError(400, "模板无分录行")
	}

	var entries []CompiledEntry
	totalDebit := decimal.Zero
	totalCredit := decimal.Zero

	for _, line := range lines {
		if line.ConditionExpr != "" && !evalCondition(line.ConditionExpr, pc) {
			continue
		}
		amt := resolveAmount(line.AmountExpr, pc)
		if amt.IsZero() {
			continue
		}
		subjectID, subjectCode, err := e.resolveSubject(ctx, pc.BookID, line.SubjectRole, pc.SceneCode, pc.ChannelCode)
		if err != nil {
			return nil, err
		}
		entry := CompiledEntry{
			LineNo: line.LineNo, DcFlag: line.DcFlag,
			SubjectID: subjectID, SubjectCode: subjectCode,
			AccountRole: line.AccountRole, Amount: amt,
			Summary: pc.SceneCode + "/" + pc.BizNo,
		}
		if strings.EqualFold(line.DcFlag, "DEBIT") {
			totalDebit = totalDebit.Add(amt)
		} else {
			totalCredit = totalCredit.Add(amt)
		}
		entries = append(entries, entry)
	}

	diff := totalDebit.Sub(totalCredit).Abs()
	return &CompileResult{
		RuleID: rule.ID, TemplateID: rule.TemplateID, Entries: entries,
		TotalDebit: totalDebit, TotalCredit: totalCredit,
		Balanced: diff.LessThanOrEqual(decimal.NewFromFloat(0.01)),
	}, nil
}

func (e *Engine) Preview(ctx context.Context, req dto.RuleEngineRequest) (*CompileResult, error) {
	pc := fromRequest(req)
	rule, err := e.MatchRule(ctx, pc)
	if err != nil {
		return nil, err
	}
	return e.Compile(ctx, rule, pc)
}

func (e *Engine) resolveSubject(ctx context.Context, bookID uint, role, sceneCode, channelCode string) (uint, string, error) {
	if role == "" {
		return 0, "", common.NewBizError(400, "科目角色为空")
	}
	var mappings []model.AcctSubjectRoleMapping
	e.db.WithContext(ctx).Where("book_id = ? AND subject_role = ? AND status = 'ACTIVE'", bookID, role).
		Order("priority asc").Find(&mappings)
	for _, m := range mappings {
		if m.SceneCode != "" && m.SceneCode != sceneCode {
			continue
		}
		if m.ChannelCode != "" && m.ChannelCode != channelCode {
			continue
		}
		var sub model.AcctSubject
		if err := e.db.WithContext(ctx).First(&sub, m.SubjectID).Error; err != nil {
			continue
		}
		return sub.ID, sub.SubjectCode, nil
	}
	return 0, "", common.NewBizError(404, "未找到科目角色映射: "+role)
}

func resolveAmount(expr string, pc PostingContext) decimal.Decimal {
	switch strings.ToUpper(expr) {
	case "FEE":
		return pc.FeeAmount
	case "NET":
		return pc.Amount.Sub(pc.FeeAmount)
	case "PRINCIPAL":
		return pc.Amount
	default:
		return pc.Amount
	}
}

func evalCondition(expr string, pc PostingContext) bool {
	expr = strings.TrimSpace(expr)
	if strings.Contains(expr, "channelCode==") {
		parts := strings.SplitN(expr, "==", 2)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[1]) == pc.ChannelCode
		}
	}
	if strings.Contains(expr, "fundSource==") {
		parts := strings.SplitN(expr, "==", 2)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[1]) == pc.FundSource
		}
	}
	return true
}

func fromRequest(req dto.RuleEngineRequest) PostingContext {
	eventCode := req.EventCode
	if eventCode == "" {
		eventCode = "PAY_SUCCESS"
	}
	return PostingContext{
		BookID: req.BookID, SceneCode: req.SceneCode, EventCode: eventCode,
		ChannelCode: req.ChannelCode, FundSource: req.FundSource,
		BizNo: req.BizNo, Amount: req.Amount, FeeAmount: req.FeeAmount,
		Direction: req.Direction, PayerAccountID: req.PayerAccountID, PayeeAccountID: req.PayeeAccountID,
	}
}

func FromEvent(evt common.AccountTransactionEvent) PostingContext {
	eventCode := evt.EventCode
	if eventCode == "" {
		eventCode = "PAY_SUCCESS"
	}
	return PostingContext{
		BookID: evt.BookID, SceneCode: evt.SceneCode, EventCode: eventCode,
		ChannelCode: evt.ChannelCode, FundSource: evt.FundSource,
		BizNo: evt.BizNo, Amount: evt.Amount, Direction: evt.Direction,
		PayerAccountID: evt.PayerAccountID, PayeeAccountID: evt.PayeeAccountID,
	}
}
