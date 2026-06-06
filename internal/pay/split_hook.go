package pay

import (
	"context"

	"gowork/internal/model"

	"github.com/shopspring/decimal"
)

// SplitHook triggers profit-sharing on pay/refund lifecycle events.
type SplitHook interface {
	OnPaySuccess(ctx context.Context, order *model.PayOrder) error
	OnRefund(ctx context.Context, payOrderNo, refundOrderNo string, amount decimal.Decimal, fullRefund bool) error
}
