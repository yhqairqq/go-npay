package accounting

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gowork/internal/accounting/ruleengine"
	"gowork/internal/common"
	"gowork/internal/dto"
	"gowork/internal/event"
	"gowork/internal/model"

	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	engine *ruleengine.Engine
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db, engine: ruleengine.NewEngine(db)}
}

type PostingResult struct {
	Success       bool   `json:"success"`
	Skipped       bool   `json:"skipped"`
	SkipReason    string `json:"skipReason"`
	Buffered      bool   `json:"buffered"`
	VoucherID     uint   `json:"voucherId"`
	VoucherNo     string `json:"voucherNo"`
	IdempotentKey string `json:"idempotentKey"`
}

func (s *Service) OnAccountTransaction(evt common.AccountTransactionEvent) {
	ctx := context.Background()
	pc := ruleengine.FromEvent(evt)
	rule, err := s.engine.MatchRule(ctx, pc)
	if err != nil || rule == nil {
		return
	}
	if rule.PostingTrigger == "BIZ_ONCE" && !strings.EqualFold(evt.Direction, rule.PostingTriggerDirection) {
		return
	}
	idempotentKey := fmt.Sprintf("POST_%d", evt.FlowID)
	if rule.PostingTrigger == "BIZ_ONCE" {
		idempotentKey = "POST_BIZ_" + evt.BizNo
	}
	if rule.PostingMode == common.PostingModeBuffered {
		payload, _ := json.Marshal(evt)
		s.db.Create(&model.AcctPostingBuffer{
			BookID: evt.BookID, AccountFlowID: evt.FlowID, SceneCode: evt.SceneCode,
			BizNo: evt.BizNo, PayloadJSON: string(payload), PostingMode: common.PostingModeBuffered,
			Status: common.BufferStatusPending,
		})
		return
	}
	s.postFromEvent(ctx, evt, idempotentKey, "system-"+strings.ToLower(evt.SceneCode), true)
}

func (s *Service) Preview(ctx context.Context, req dto.RuleEngineRequest) (map[string]any, error) {
	result, err := s.engine.Preview(ctx, req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ruleId": result.RuleID, "templateId": result.TemplateID,
		"entries": result.Entries, "totalDebit": result.TotalDebit,
		"totalCredit": result.TotalCredit, "balanced": result.Balanced,
	}, nil
}

func (s *Service) Execute(ctx context.Context, req dto.RuleEngineRequest) (*PostingResult, error) {
	idempotentKey := "POST_BIZ_" + req.BizNo
	evt := common.AccountTransactionEvent{
		BookID: req.BookID, SceneCode: req.SceneCode, BizNo: req.BizNo,
		Direction: req.Direction, Amount: req.Amount, ChannelCode: req.ChannelCode,
		FundSource: req.FundSource, EventCode: req.EventCode,
		PayerAccountID: req.PayerAccountID, PayeeAccountID: req.PayeeAccountID,
		TransTime: time.Now(), AccountingDate: time.Now(),
	}
	v, err := s.postFromEvent(ctx, evt, idempotentKey, req.Operator, false)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return &PostingResult{Success: false}, nil
	}
	return &PostingResult{Success: true, VoucherID: v.ID, VoucherNo: v.VoucherNo, IdempotentKey: idempotentKey}, nil
}

func (s *Service) postFromEvent(ctx context.Context, evt common.AccountTransactionEvent, idempotentKey, operator string, autoPost bool) (*model.AcctVoucher, error) {
	pc := ruleengine.FromEvent(evt)
	rule, err := s.engine.MatchRule(ctx, pc)
	if err != nil {
		return nil, err
	}
	compiled, err := s.engine.Compile(ctx, rule, pc)
	if err != nil {
		return nil, err
	}
	if !compiled.Balanced {
		return nil, common.NewBizError(400, "分录借贷不平衡")
	}

	now := time.Now()
	v := model.AcctVoucher{
		BookID: evt.BookID, VoucherDate: now, PeriodYear: now.Year(), PeriodMonth: int(now.Month()),
		VoucherType: "GENERAL", Summary: evt.Summary,
		TotalDebit: compiled.TotalDebit, TotalCredit: compiled.TotalCredit,
		Maker: operator, IdempotentKey: idempotentKey, SourceBizNo: evt.BizNo,
	}
	var entries []model.AcctVoucherEntry
	for _, e := range compiled.Entries {
		entry := model.AcctVoucherEntry{
			LineNo: e.LineNo, SubjectID: e.SubjectID, SubjectCode: e.SubjectCode, Summary: e.Summary,
		}
		if strings.EqualFold(e.DcFlag, "DEBIT") {
			entry.DebitAmount = e.Amount
		} else {
			entry.CreditAmount = e.Amount
		}
		entries = append(entries, entry)
	}
	return s.createVoucherWithEntries(ctx, v, entries, autoPost)
}

func (s *Service) FlushBuffer(ctx context.Context, bookID uint, limit int) (int, error) {
	var buffers []model.AcctPostingBuffer
	q := s.db.WithContext(ctx).Where("status = ?", common.BufferStatusPending)
	if bookID > 0 {
		q = q.Where("book_id = ?", bookID)
	}
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&buffers).Error; err != nil {
		return 0, err
	}
	count := 0
	for _, buf := range buffers {
		var evt common.AccountTransactionEvent
		if err := json.Unmarshal([]byte(buf.PayloadJSON), &evt); err != nil {
			buf.Status = "FAILED"
			buf.ErrorMsg = err.Error()
			s.db.Save(&buf)
			continue
		}
		key := fmt.Sprintf("POST_%d", evt.FlowID)
		if _, err := s.postFromEvent(ctx, evt, key, "system-buffer", true); err == nil {
			now := time.Now()
			buf.Status = common.BufferStatusProcessed
			buf.ProcessedAt = &now
			s.db.Save(&buf)
			count++
		}
	}
	return count, nil
}

func (s *Service) ListBooks(ctx context.Context) ([]model.AcctBook, error) {
	var books []model.AcctBook
	err := s.db.WithContext(ctx).Find(&books).Error
	return books, err
}

func (s *Service) ListSubjects(ctx context.Context, bookID uint) ([]model.AcctSubject, error) {
	var subjects []model.AcctSubject
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Find(&subjects).Error
	return subjects, err
}

func (s *Service) ListVouchers(ctx context.Context, bookID uint) ([]model.AcctVoucher, error) {
	var vouchers []model.AcctVoucher
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Order("id desc").Find(&vouchers).Error
	return vouchers, err
}

var _ event.Listener = (*Service)(nil)
