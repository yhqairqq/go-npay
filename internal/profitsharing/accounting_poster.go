package profitsharing

import (
	"context"

	"github.com/shopspring/decimal"
)

type ManualPostingRequest struct {
	BookID    uint
	SceneCode string
	BizNo     string
	Amount    decimal.Decimal
	Operator  string
}

type ManualPostingResult struct {
	VoucherID uint
}

type AccountingPoster interface {
	ExecuteManual(ctx context.Context, req ManualPostingRequest) (*ManualPostingResult, error)
}
