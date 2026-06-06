package profitsharing

import (
	"context"
	"log"

	"gowork/internal/model"
	"gowork/internal/pay"

	"github.com/shopspring/decimal"
)

type PaySplitBridge struct {
	svc *Service
}

func NewPaySplitBridge(svc *Service) *PaySplitBridge {
	return &PaySplitBridge{svc: svc}
}

var _ pay.SplitHook = (*PaySplitBridge)(nil)

func (b *PaySplitBridge) OnPaySuccess(ctx context.Context, order *model.PayOrder) error {
	if b.svc.asyncSplit && b.svc.publisher != nil {
		if err := b.svc.EnqueueSplitForPayOrder(ctx, order.PayOrderNo); err != nil {
			log.Printf("[profit-sharing] enqueue split failed payOrderNo=%s: %v", order.PayOrderNo, err)
			return err
		}
		return nil
	}
	_, err := b.svc.ExecuteForPayOrder(ctx, order)
	if err != nil {
		log.Printf("[profit-sharing] auto split failed payOrderNo=%s: %v", order.PayOrderNo, err)
		return err
	}
	return nil
}

func (b *PaySplitBridge) OnRefund(ctx context.Context, payOrderNo, refundOrderNo string, amount decimal.Decimal, fullRefund bool) error {
	var splitOrder model.PsSplitOrder
	err := b.svc.db.WithContext(ctx).Where("pay_order_no = ? AND status = 'SUCCESS'", payOrderNo).
		Order("id desc").First(&splitOrder).Error
	if err != nil {
		return nil // no split to reverse
	}
	_, err = b.svc.Reverse(ctx, ReverseRequest{
		OriginalSplitNo: splitOrder.SplitNo,
		RefundBizNo:     refundOrderNo,
		RefundAmount:    amount,
		FullRefund:      fullRefund,
		IdempotentKey:   refundOrderNo,
	})
	if err != nil {
		log.Printf("[profit-sharing] reverse split failed refund=%s: %v", refundOrderNo, err)
	}
	return err
}
