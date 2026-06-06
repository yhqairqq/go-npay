package accounting

import (
	"context"
	"fmt"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type VoucherDetail struct {
	Voucher model.AcctVoucher        `json:"voucher"`
	Entries []model.AcctVoucherEntry `json:"entries"`
}

func (s *Service) GetVoucherDetail(ctx context.Context, id uint) (*VoucherDetail, error) {
	var v model.AcctVoucher
	if err := s.db.WithContext(ctx).First(&v, id).Error; err != nil {
		return nil, err
	}
	var entries []model.AcctVoucherEntry
	s.db.WithContext(ctx).Where("voucher_id = ?", id).Order("line_no").Find(&entries)
	return &VoucherDetail{Voucher: v, Entries: entries}, nil
}

func (s *Service) SubmitVoucher(ctx context.Context, id uint, operator string) (*model.AcctVoucher, error) {
	var v model.AcctVoucher
	if err := s.db.WithContext(ctx).First(&v, id).Error; err != nil {
		return nil, err
	}
	if v.Status != common.VoucherStatusDraft {
		return nil, common.NewBizError(400, "仅草稿凭证可提交")
	}
	now := time.Now()
	v.Status = common.VoucherStatusSubmitted
	v.Maker = operator
	v.SubmittedAt = &now
	if err := s.db.WithContext(ctx).Save(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Service) ApproveVoucher(ctx context.Context, id uint, reviewer string) (*model.AcctVoucher, error) {
	var v model.AcctVoucher
	if err := s.db.WithContext(ctx).First(&v, id).Error; err != nil {
		return nil, err
	}
	if v.Status != common.VoucherStatusSubmitted {
		return nil, common.NewBizError(400, "仅已提交凭证可审核")
	}
	now := time.Now()
	v.Status = common.VoucherStatusApproved
	v.Reviewer = reviewer
	v.ApprovedAt = &now
	if err := s.db.WithContext(ctx).Save(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Service) PostVoucher(ctx context.Context, id uint, poster string) (*model.AcctVoucher, error) {
	var v model.AcctVoucher
	if err := s.db.WithContext(ctx).First(&v, id).Error; err != nil {
		return nil, err
	}
	if v.Status != common.VoucherStatusApproved {
		return nil, common.NewBizError(400, "仅已审核凭证可记账")
	}
	var entries []model.AcctVoucherEntry
	if err := s.db.WithContext(ctx).Where("voucher_id = ?", id).Find(&entries).Error; err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, common.NewBizError(400, "凭证无分录")
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		v.Status = common.VoucherStatusPosted
		v.Poster = poster
		v.PostedAt = &now
		if err := tx.Save(&v).Error; err != nil {
			return err
		}
		for _, e := range entries {
			if err := s.updateLedgerBalance(tx, v, e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Service) VoidVoucher(ctx context.Context, id uint, operator string) (*model.AcctVoucher, error) {
	var v model.AcctVoucher
	if err := s.db.WithContext(ctx).First(&v, id).Error; err != nil {
		return nil, err
	}
	if v.Status == common.VoucherStatusPosted {
		return nil, common.NewBizError(400, "已记账凭证不可作废，请使用红冲")
	}
	if v.Status == common.VoucherStatusReversed {
		return nil, common.NewBizError(400, "凭证已红冲")
	}
	if v.Status == common.VoucherStatusVoid {
		return nil, common.NewBizError(400, "凭证已作废")
	}
	v.Status = common.VoucherStatusVoid
	v.Reviewer = operator
	if err := s.db.WithContext(ctx).Save(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

// ReverseVoucher creates a red reversal voucher for a POSTED voucher (红冲).
func (s *Service) ReverseVoucher(ctx context.Context, id uint, operator string) (*VoucherDetail, error) {
	var orig model.AcctVoucher
	if err := s.db.WithContext(ctx).First(&orig, id).Error; err != nil {
		return nil, err
	}
	if orig.Status == common.VoucherStatusReversed {
		return nil, common.NewBizError(400, "凭证已红冲")
	}
	if orig.Status != common.VoucherStatusPosted {
		return nil, common.NewBizError(400, "仅已记账凭证可红冲")
	}

	reverseKey := fmt.Sprintf("REVERSE_%d", orig.ID)
	var existing model.AcctVoucher
	if err := s.db.WithContext(ctx).Where("book_id = ? AND idempotent_key = ?", orig.BookID, reverseKey).
		First(&existing).Error; err == nil {
		return s.GetVoucherDetail(ctx, existing.ID)
	}

	var origEntries []model.AcctVoucherEntry
	if err := s.db.WithContext(ctx).Where("voucher_id = ?", id).Order("line_no").Find(&origEntries).Error; err != nil {
		return nil, err
	}
	if len(origEntries) == 0 {
		return nil, common.NewBizError(400, "原凭证无分录")
	}

	now := time.Now()
	reversal := model.AcctVoucher{
		BookID: orig.BookID, VoucherDate: now,
		PeriodYear: now.Year(), PeriodMonth: int(now.Month()),
		VoucherType: "REVERSAL",
		Summary:     fmt.Sprintf("红冲凭证 %s", orig.VoucherNo),
		TotalDebit:  orig.TotalCredit, TotalCredit: orig.TotalDebit,
		Status: common.VoucherStatusPosted, Maker: operator, Poster: operator,
		IdempotentKey: reverseKey, SourceBizNo: orig.SourceBizNo,
	}
	reversal.PostedAt = &now

	var revEntries []model.AcctVoucherEntry
	for _, e := range origEntries {
		revEntries = append(revEntries, model.AcctVoucherEntry{
			LineNo: e.LineNo, SubjectID: e.SubjectID, SubjectCode: e.SubjectCode,
			Summary:      "红冲-" + e.Summary,
			DebitAmount:  e.CreditAmount,
			CreditAmount: e.DebitAmount,
		})
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&reversal).Error; err != nil {
			return err
		}
		for i := range revEntries {
			revEntries[i].VoucherID = reversal.ID
			if err := tx.Create(&revEntries[i]).Error; err != nil {
				return err
			}
			if err := s.updateLedgerBalance(tx, reversal, revEntries[i]); err != nil {
				return err
			}
		}
		orig.Status = common.VoucherStatusReversed
		return tx.Save(&orig).Error
	})
	if err != nil {
		return nil, err
	}
	return &VoucherDetail{Voucher: reversal, Entries: revEntries}, nil
}

func (s *Service) updateLedgerBalance(tx *gorm.DB, v model.AcctVoucher, e model.AcctVoucherEntry) error {
	var bal model.AcctLedgerBalance
	err := tx.Where("book_id = ? AND period_year = ? AND period_month = ? AND subject_id = ?",
		v.BookID, v.PeriodYear, v.PeriodMonth, e.SubjectID).First(&bal).Error
	if err != nil {
		bal = model.AcctLedgerBalance{
			BookID: v.BookID, PeriodYear: v.PeriodYear, PeriodMonth: v.PeriodMonth,
			SubjectID: e.SubjectID, SubjectCode: e.SubjectCode,
		}
	}
	bal.PeriodDebit = bal.PeriodDebit.Add(e.DebitAmount)
	bal.PeriodCredit = bal.PeriodCredit.Add(e.CreditAmount)
	bal.ClosingDebit = bal.OpeningDebit.Add(bal.PeriodDebit).Sub(bal.OpeningCredit.Add(bal.PeriodCredit))
	if bal.ClosingDebit.IsNegative() {
		bal.ClosingCredit = bal.ClosingDebit.Neg()
		bal.ClosingDebit = decimal.Zero
	}
	return tx.Save(&bal).Error
}

func (s *Service) createVoucherWithEntries(ctx context.Context, v model.AcctVoucher, entries []model.AcctVoucherEntry, autoPost bool) (*model.AcctVoucher, error) {
	var existing model.AcctVoucher
	if v.IdempotentKey != "" {
		if err := s.db.WithContext(ctx).Where("book_id = ? AND idempotent_key = ?", v.BookID, v.IdempotentKey).First(&existing).Error; err == nil {
			return &existing, nil
		}
	}
	if v.VoucherNo == "" {
		v.VoucherNo = fmt.Sprintf("V%d", time.Now().UnixMilli())
	}
	if v.Status == "" {
		v.Status = common.VoucherStatusDraft
	}
	if autoPost {
		v.Status = common.VoucherStatusPosted
		now := time.Now()
		v.PostedAt = &now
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
			if autoPost {
				if err := s.updateLedgerBalance(tx, v, entries[i]); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v, nil
}
