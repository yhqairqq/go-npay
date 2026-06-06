package rpcsvc

import (
	"context"
	"encoding/json"

	npaygen "gowork/kitex_gen/npay"
	"gowork/internal/pay"
	"gowork/internal/profitsharing"

	"github.com/shopspring/decimal"
)

type NpayHandler struct {
	pay  *pay.Service
	ps   *profitsharing.Service
}

func NewNpayHandler(paySvc *pay.Service, psSvc *profitsharing.Service) *NpayHandler {
	return &NpayHandler{pay: paySvc, ps: psSvc}
}

func okResult(data any) *npaygen.ApiResult_ {
	var js string
	if data != nil {
		b, _ := json.Marshal(data)
		js = string(b)
	}
	return &npaygen.ApiResult_{Code: 0, Message: "ok", DataJson: js}
}

func errResult(msg string) *npaygen.ApiResult_ {
	return &npaygen.ApiResult_{Code: 500, Message: msg}
}

func (h *NpayHandler) PaySuccessNotify(ctx context.Context, req *npaygen.PaySuccessNotifyRequest) (*npaygen.ApiResult_, error) {
	order, err := h.pay.OnPaySuccess(ctx, req.GetPayOrderNo(), req.GetChannelTradeNo())
	if err != nil {
		return errResult(err.Error()), nil
	}
	return okResult(order), nil
}

func (h *NpayHandler) ExecuteSplit(ctx context.Context, req *npaygen.SplitExecuteRequest) (*npaygen.ApiResult_, error) {
	amt, err := decimal.NewFromString(req.GetAmount())
	if err != nil {
		return errResult("invalid amount"), nil
	}
	detail, err := h.ps.Execute(ctx, profitsharing.SplitContext{
		BookID: uint(req.GetBookId()), MerchantID: uint(req.GetMerchantId()),
		BizNo: req.GetBizNo(), PayOrderNo: req.GetPayOrderNo(),
		ChannelCode: req.GetChannelCode(), TxnAmount: amt,
		IdempotentKey: req.GetIdempotentKey(),
	})
	if err != nil {
		return errResult(err.Error()), nil
	}
	return okResult(detail), nil
}

func (h *NpayHandler) ReverseSplit(ctx context.Context, req *npaygen.SplitReverseRequest) (*npaygen.ApiResult_, error) {
	amt, _ := decimal.NewFromString(req.GetRefundAmount())
	result, err := h.ps.Reverse(ctx, profitsharing.ReverseRequest{
		OriginalSplitNo: req.GetOriginalSplitNo(),
		RefundBizNo:     req.GetRefundBizNo(),
		RefundAmount:    amt,
		FullRefund:      req.GetFullRefund(),
		IdempotentKey:   req.GetIdempotentKey(),
	})
	if err != nil {
		return errResult(err.Error()), nil
	}
	return okResult(result), nil
}

func (h *NpayHandler) Health(_ context.Context, ping string) (*npaygen.ApiResult_, error) {
	return okResult(map[string]string{"ping": ping, "status": "ok"}), nil
}
