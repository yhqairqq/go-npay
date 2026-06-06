package accounting

import (
	"context"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"gorm.io/gorm"
)

func (s *Service) ListPeriods(ctx context.Context, bookID uint) ([]model.AcctPeriod, error) {
	var list []model.AcctPeriod
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Order("period_year desc, period_month desc").Find(&list).Error
	return list, err
}

func (s *Service) ClosePeriod(ctx context.Context, bookID uint, year, month int, operator string) (*model.AcctPeriod, error) {
	var p model.AcctPeriod
	err := s.db.WithContext(ctx).Where("book_id = ? AND period_year = ? AND period_month = ?", bookID, year, month).First(&p).Error
	if err != nil {
		return nil, common.NewBizError(404, "会计期间不存在")
	}
	if p.Status == "CLOSED" {
		return nil, common.NewBizError(400, "期间已结账")
	}
	now := time.Now()
	p.Status = "CLOSED"
	p.ClosedAt = &now
	if err := s.db.WithContext(ctx).Save(&p).Error; err != nil {
		return nil, err
	}
	s.logAudit(ctx, bookID, "PERIOD", p.ID, "CLOSE", operator, "")
	return &p, nil
}

func (s *Service) ListTemplates(ctx context.Context, bookID uint) ([]model.AcctAccountingTemplate, error) {
	var list []model.AcctAccountingTemplate
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Find(&list).Error
	return list, err
}

func (s *Service) GetTemplateDetail(ctx context.Context, id uint) (map[string]any, error) {
	var t model.AcctAccountingTemplate
	if err := s.db.WithContext(ctx).First(&t, id).Error; err != nil {
		return nil, err
	}
	var lines []model.AcctAccountingTemplateLine
	s.db.WithContext(ctx).Where("template_id = ?", id).Order("line_no").Find(&lines)
	return map[string]any{"template": t, "lines": lines}, nil
}

func (s *Service) ListLedgerBalances(ctx context.Context, bookID uint, year, month int) ([]model.AcctLedgerBalance, error) {
	var list []model.AcctLedgerBalance
	q := s.db.WithContext(ctx).Where("book_id = ?", bookID)
	if year > 0 {
		q = q.Where("period_year = ?", year)
	}
	if month > 0 {
		q = q.Where("period_month = ?", month)
	}
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) ListAuditLogs(ctx context.Context, bookID uint, bizType string) ([]model.AcctAuditLog, error) {
	q := s.db.WithContext(ctx).Where("book_id = ?", bookID)
	if bizType != "" {
		q = q.Where("biz_type = ?", bizType)
	}
	var list []model.AcctAuditLog
	err := q.Order("id desc").Limit(200).Find(&list).Error
	return list, err
}

func (s *Service) logAudit(ctx context.Context, bookID uint, bizType string, bizID uint, action, operator, detail string) {
	s.db.WithContext(ctx).Create(&model.AcctAuditLog{
		BookID: bookID, BizType: bizType, BizID: bizID, Action: action, Operator: operator, Detail: detail,
	})
}

func (s *Service) AuditVoucherAction(ctx context.Context, bookID, voucherID uint, action, operator string) {
	s.logAudit(ctx, bookID, "VOUCHER", voucherID, action, operator, "")
}

func (s *Service) CreateManualVoucher(ctx context.Context, v model.AcctVoucher, entries []model.AcctVoucherEntry) (*model.AcctVoucher, error) {
	if v.Status == "" {
		v.Status = common.VoucherStatusDraft
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		for i := range entries {
			entries[i].VoucherID = v.ID
			if err := tx.Create(&entries[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logAudit(ctx, v.BookID, "VOUCHER", v.ID, "CREATE", v.Maker, v.Summary)
	return &v, nil
}

func (s *Service) StartBufferFlushJob(ctx context.Context, interval time.Duration, bookID uint, limit int) {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = s.FlushBuffer(context.Background(), bookID, limit)
			}
		}
	}()
}
