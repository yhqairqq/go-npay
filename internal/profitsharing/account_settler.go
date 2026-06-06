package profitsharing

import (
	"context"

	"gowork/internal/account"
	"gowork/internal/dto"

	"github.com/shopspring/decimal"
)

type AccountSettler interface {
	TransferSplit(ctx context.Context, payerID, payeeID uint, bizNo, idempotentKey string, amount decimal.Decimal) error
}

type AccountSettlerBridge struct {
	svc *account.Service
}

func NewAccountSettlerBridge(svc *account.Service) *AccountSettlerBridge {
	return &AccountSettlerBridge{svc: svc}
}

func (b *AccountSettlerBridge) TransferSplit(ctx context.Context, payerID, payeeID uint, bizNo, idempotentKey string, amount decimal.Decimal) error {
	return b.svc.Transfer(ctx, dto.AccountTransferRequest{
		PayerAccountID: payerID,
		PayeeAccountID: payeeID,
		SceneCode:      "SPLIT_SETTLE",
		BizNo:          bizNo,
		IdempotentKey:  idempotentKey,
		Amount:         amount,
		Summary:        "分账结算",
	})
}
