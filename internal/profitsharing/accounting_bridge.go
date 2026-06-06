package profitsharing

import (
	"context"

	"gowork/internal/accounting"
	"gowork/internal/dto"
)

type AccountingBridge struct {
	svc *accounting.Service
}

func NewAccountingBridge(svc *accounting.Service) *AccountingBridge {
	return &AccountingBridge{svc: svc}
}

func (b *AccountingBridge) ExecuteManual(ctx context.Context, req ManualPostingRequest) (*ManualPostingResult, error) {
	result, err := b.svc.Execute(ctx, dto.RuleEngineRequest{
		BookID: req.BookID, SceneCode: req.SceneCode, BizNo: req.BizNo,
		Amount: req.Amount, Operator: req.Operator, EventCode: "SPLIT_SUCCESS",
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return &ManualPostingResult{VoucherID: result.VoucherID}, nil
}
