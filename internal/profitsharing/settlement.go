package profitsharing

import (
	"context"
	"fmt"
	"time"

	"gowork/internal/model"

	"github.com/shopspring/decimal"
)

func (s *Service) recordSuspense(ctx context.Context, splitOrderID uint, detailID *uint, amount decimal.Decimal, suspenseType, remark string) error {
	if amount.IsZero() {
		return nil
	}
	rec := model.PsSplitSuspense{
		SplitOrderID: &splitOrderID,
		SuspenseType: suspenseType,
		Amount:       amount,
		Status:       "OPEN",
		Remark:       remark,
	}
	if detailID != nil {
		rec.DetailID = detailID
	}
	return s.db.WithContext(ctx).Create(&rec).Error
}

func (s *Service) settleDetails(ctx context.Context, order *model.PsSplitOrder, details []model.PsSplitDetail) {
	var payerAccountID uint
	if order.PayOrderNo != "" {
		var payOrder model.PayOrder
		if err := s.db.WithContext(ctx).Where("pay_order_no = ?", order.PayOrderNo).First(&payOrder).Error; err == nil {
			payerAccountID = payOrder.PayeeAccountID
		}
	}

	for i := range details {
		d := &details[i]
		if d.PartyID == nil || d.Amount.IsZero() {
			continue
		}
		var pa model.PsPartyAccount
		err := s.db.WithContext(ctx).Where("party_id = ? AND is_default = 1 AND status = 'ACTIVE'", *d.PartyID).
			First(&pa).Error
		if err != nil || pa.AccountID == nil {
			_ = s.recordSuspense(ctx, order.ID, &d.ID, d.Amount, "CONFIG_ERROR",
				fmt.Sprintf("参与方 %d 无默认账户绑定", *d.PartyID))
			d.Status = "SUSPENDED"
			s.db.WithContext(ctx).Save(d)
			continue
		}
		d.TargetAccountID = pa.AccountID
		if s.settler != nil && payerAccountID > 0 {
			if err := s.settler.TransferSplit(ctx, payerAccountID, *pa.AccountID, order.SplitNo, d.DetailNo, d.Amount); err != nil {
				_ = s.recordSuspense(ctx, order.ID, &d.ID, d.Amount, "TRANSFER_FAIL", err.Error())
				d.Status = "SUSPENDED"
				s.db.WithContext(ctx).Save(d)
				continue
			}
		}
		now := time.Now()
		d.ExecutedAt = &now
		d.Status = "SUCCESS"
		s.db.WithContext(ctx).Save(d)
	}
	order.Status = "SUCCESS"
	now := time.Now()
	order.SplitAt = &now
	s.db.WithContext(ctx).Save(order)
}

func (s *Service) postSplitAccounting(ctx context.Context, order *model.PsSplitOrder) {
	scene := "SPLIT_SETTLE"
	var rs model.PsRuleSet
	if err := s.db.WithContext(ctx).First(&rs, order.RuleSetID).Error; err == nil && rs.SceneCode != "" {
		scene = rs.SceneCode
	}
	if s.accounting == nil {
		return
	}
	result, err := s.accounting.ExecuteManual(ctx, ManualPostingRequest{
		BookID: order.BookID, SceneCode: scene, BizNo: order.SplitNo,
		Amount: order.BaseAmount, Operator: "split-engine",
	})
	if err != nil {
		order.AccountingStatus = "FAILED"
		s.db.WithContext(ctx).Save(order)
		return
	}
	if result != nil && result.VoucherID > 0 {
		vid := result.VoucherID
		order.VoucherID = &vid
		order.AccountingStatus = "SUCCESS"
		s.db.WithContext(ctx).Save(order)
	}
}
