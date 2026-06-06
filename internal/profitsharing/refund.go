package profitsharing

import (
	"context"
	"fmt"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ReverseRequest struct {
	OriginalSplitNo string
	RefundBizNo     string
	RefundAmount    decimal.Decimal
	FullRefund      bool
	IdempotentKey   string
}

type ReverseResult struct {
	Refund model.PsSplitRefund         `json:"refund"`
	Details []model.PsSplitRefundDetail `json:"details"`
}

func (s *Service) Reverse(ctx context.Context, req ReverseRequest) (*ReverseResult, error) {
	if req.OriginalSplitNo == "" || req.RefundBizNo == "" {
		return nil, common.NewBizError(400, "originalSplitNo/refundBizNo 不能为空")
	}
	if req.IdempotentKey == "" {
		req.IdempotentKey = req.RefundBizNo
	}

	var origOrder model.PsSplitOrder
	if err := s.db.WithContext(ctx).Where("split_no = ?", req.OriginalSplitNo).First(&origOrder).Error; err != nil {
		return nil, common.NewBizError(404, "原分账单不存在")
	}
	if origOrder.Status == "REVERSED" {
		return nil, common.NewBizError(400, "分账单已回冲")
	}
	if origOrder.Status != "SUCCESS" {
		return nil, common.NewBizError(400, "仅 SUCCESS 状态可分账回冲")
	}

	var existing model.PsSplitRefund
	if err := s.db.WithContext(ctx).Where("original_split_id = ? AND idempotent_key = ?", origOrder.ID, req.IdempotentKey).
		First(&existing).Error; err == nil {
		return s.getReverseResult(ctx, existing.ID)
	}

	refundAmt := req.RefundAmount
	if req.FullRefund || refundAmt.IsZero() {
		refundAmt = origOrder.BaseAmount
		req.FullRefund = true
	}
	if refundAmt.GreaterThan(origOrder.BaseAmount) {
		return nil, common.NewBizError(400, "回冲金额不能超过原分账基数")
	}

	ratio := refundAmt.Div(origOrder.BaseAmount)
	if origOrder.BaseAmount.IsZero() {
		return nil, common.NewBizError(400, "原分账基数为零")
	}

	var origDetails []model.PsSplitDetail
	s.db.WithContext(ctx).Where("split_order_id = ? AND exec_phase IN ?", origOrder.ID, []string{"DEDUCTION", "ALLOCATION", "TAIL"}).
		Order("exec_phase, seq_no").Find(&origDetails)

	snapshotID := uint(0)
	if origOrder.SnapshotID != nil {
		snapshotID = *origOrder.SnapshotID
	}
	refundType := "PARTIAL"
	if req.FullRefund {
		refundType = "FULL"
	}

	now := time.Now()
	refund := model.PsSplitRefund{
		RefundNo:        fmt.Sprintf("SR%d", now.UnixMilli()),
		OriginalSplitID: origOrder.ID,
		OriginalSplitNo: origOrder.SplitNo,
		RefundBizNo:     req.RefundBizNo,
		RefundType:      refundType,
		RefundAmount:    refundAmt,
		Status:          "SUCCESS",
		SnapshotID:      snapshotID,
		IdempotentKey:   req.IdempotentKey,
		ReversedAt:      &now,
	}

	var details []model.PsSplitRefundDetail
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&refund).Error; err != nil {
			return err
		}
		sumReversed := decimal.Zero
		for _, od := range origDetails {
			revAmt := od.Amount.Mul(ratio).Round(2)
			if revAmt.IsZero() {
				continue
			}
			partyID := uint(0)
			if od.PartyID != nil {
				partyID = *od.PartyID
			}
			rd := model.PsSplitRefundDetail{
				RefundID:         refund.ID,
				OriginalDetailID: od.ID,
				PartyID:          partyID,
				ReverseAmount:    revAmt,
				Status:           "SUCCESS",
			}
			if err := tx.Create(&rd).Error; err != nil {
				return err
			}
			details = append(details, rd)
			sumReversed = sumReversed.Add(revAmt)
		}
		if req.FullRefund {
			origOrder.Status = "REVERSED"
			if err := tx.Save(&origOrder).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ReverseResult{Refund: refund, Details: details}, nil
}

func (s *Service) GetReverse(ctx context.Context, refundNo string) (*ReverseResult, error) {
	var refund model.PsSplitRefund
	if err := s.db.WithContext(ctx).Where("refund_no = ?", refundNo).First(&refund).Error; err != nil {
		return nil, err
	}
	return s.getReverseResult(ctx, refund.ID)
}

func (s *Service) getReverseResult(ctx context.Context, refundID uint) (*ReverseResult, error) {
	var refund model.PsSplitRefund
	s.db.WithContext(ctx).First(&refund, refundID)
	var details []model.PsSplitRefundDetail
	s.db.WithContext(ctx).Where("refund_id = ?", refundID).Find(&details)
	return &ReverseResult{Refund: refund, Details: details}, nil
}

func (s *Service) ExecuteForPayOrder(ctx context.Context, order *model.PayOrder) (*SplitOrderDetail, error) {
	if order == nil || order.Status != common.PayStatusSuccess {
		return nil, nil
	}
	sc := SplitContext{
		BookID: order.BookID, MerchantID: order.MerchantID,
		BizNo: order.PayOrderNo, PayOrderNo: order.PayOrderNo,
		ChannelCode: order.ChannelCode, TxnAmount: order.Amount,
		IdempotentKey: fmt.Sprintf("%d:%s", order.MerchantID, order.PayOrderNo),
		BizTime: time.Now(),
	}
	if order.PaidAt != nil {
		sc.BizTime = *order.PaidAt
	}
	return s.Execute(ctx, sc)
}
