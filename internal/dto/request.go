package dto

import "github.com/shopspring/decimal"

type AccountTransRequest struct {
	AccountID      uint            `json:"accountId" binding:"required"`
	SceneCode      string          `json:"sceneCode" binding:"required"`
	BizNo          string          `json:"bizNo" binding:"required"`
	IdempotentKey  string          `json:"idempotentKey"`
	Direction      string          `json:"direction" binding:"required"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
	Summary        string          `json:"summary"`
	FundSource     string          `json:"fundSource"`
	ChannelCode    string          `json:"channelCode"`
	PayerAccountID *uint           `json:"payerAccountId"`
	PayeeAccountID *uint           `json:"payeeAccountId"`
	FeeAmount      decimal.Decimal `json:"feeAmount"`
}

type AccountTransferRequest struct {
	PayerAccountID uint            `json:"payerAccountId" binding:"required"`
	PayeeAccountID uint            `json:"payeeAccountId" binding:"required"`
	SceneCode      string          `json:"sceneCode" binding:"required"`
	BizNo          string          `json:"bizNo" binding:"required"`
	IdempotentKey  string          `json:"idempotentKey"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
	Summary        string          `json:"summary"`
	FundSource     string          `json:"fundSource"`
	ChannelCode    string          `json:"channelCode"`
}

type AccountFreezeRequest struct {
	CustomerAccountID uint            `json:"customerAccountId" binding:"required"`
	Amount            decimal.Decimal `json:"amount" binding:"required"`
	FreezeType        string          `json:"freezeType" binding:"required"`
	FreezeReason      string          `json:"freezeReason"`
	BizNo             string          `json:"bizNo" binding:"required"`
}

type AccountUnfreezeRequest struct {
	FreezeNo string          `json:"freezeNo" binding:"required"`
	Amount   decimal.Decimal `json:"amount" binding:"required"`
}

type PayCreateRequest struct {
	MerchantID      uint            `json:"merchantId" binding:"required"`
	MerchantOrderNo string          `json:"merchantOrderNo" binding:"required"`
	BookID          uint            `json:"bookId" binding:"required"`
	PayerAccountID  uint            `json:"payerAccountId" binding:"required"`
	PayeeAccountID  uint            `json:"payeeAccountId" binding:"required"`
	SceneCode       string          `json:"sceneCode"`
	ChannelCode     string          `json:"channelCode"`
	Amount          decimal.Decimal `json:"amount" binding:"required"`
	Currency        string          `json:"currency"`
	Subject         string          `json:"subject"`
	IdempotentKey   string          `json:"idempotentKey"`
	PayMode         string          `json:"payMode"`
	ClientType      string          `json:"clientType"`
	AuthCode        string          `json:"authCode"`
	OpenID          string          `json:"openId"`
	ClientIP        string          `json:"clientIp"`
}

type RefundCreateRequest struct {
	PayOrderNo       string          `json:"payOrderNo" binding:"required"`
	MerchantID       uint            `json:"merchantId" binding:"required"`
	MerchantRefundNo string          `json:"merchantRefundNo" binding:"required"`
	Amount           decimal.Decimal `json:"amount" binding:"required"`
	Reason           string          `json:"reason"`
	IdempotentKey    string          `json:"idempotentKey"`
}

type TradeCreateRequest struct {
	MerchantID      uint            `json:"merchantId" binding:"required"`
	MerchantOrderNo string          `json:"merchantOrderNo" binding:"required"`
	BookID          uint            `json:"bookId" binding:"required"`
	PayerAccountID  uint            `json:"payerAccountId" binding:"required"`
	PayeeAccountID  uint            `json:"payeeAccountId" binding:"required"`
	SceneCode       string          `json:"sceneCode"`
	Amount          decimal.Decimal `json:"amount" binding:"required"`
	Currency        string          `json:"currency"`
	Subject         string          `json:"subject"`
	ClientType      string          `json:"clientType"`
}

type CashierMicropayRequest struct {
	TradeCreateRequest
	ChannelCode   string `json:"channelCode" binding:"required"`
	AuthCode      string `json:"authCode" binding:"required"`
	ClientIP      string `json:"clientIp"`
	IdempotentKey string `json:"idempotentKey"`
}

type CashierPayRequest struct {
	ChannelCode string `json:"channelCode"`
	PayMode     string `json:"payMode"`
	AuthCode    string `json:"authCode"`
	OpenID      string `json:"openId"`
	ClientIP    string `json:"clientIp"`
}

type SettlementRequest struct {
	BatchID        uint            `json:"batchId" binding:"required"`
	PayerAccountID uint            `json:"payerAccountId" binding:"required"`
	PayeeAccountID uint            `json:"payeeAccountId" binding:"required"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
	SceneCode      string          `json:"sceneCode"`
}

type RuleEngineRequest struct {
	BookID         uint            `json:"bookId" binding:"required"`
	SceneCode      string          `json:"sceneCode" binding:"required"`
	BizNo          string          `json:"bizNo" binding:"required"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
	Direction      string          `json:"direction"`
	ChannelCode    string          `json:"channelCode"`
	PayerAccountID *uint           `json:"payerAccountId"`
	PayeeAccountID *uint           `json:"payeeAccountId"`
	FundSource     string          `json:"fundSource"`
	EventCode      string          `json:"eventCode"`
	FeeAmount      decimal.Decimal `json:"feeAmount"`
	Operator       string          `json:"operator"`
}

type ChannelNotifyPayload struct {
	PayOrderNo     string `json:"payOrderNo"`
	NotifyID       string `json:"notifyId"`
	ChannelTradeNo string `json:"channelTradeNo"`
	Status         string `json:"status"`
}

type ProfitSharingPreviewRequest struct {
	BookID            uint            `json:"bookId" binding:"required"`
	MerchantID        uint            `json:"merchantId" binding:"required"`
	BizNo             string          `json:"bizNo"`
	PayOrderNo        string          `json:"payOrderNo"`
	IdempotentKey     string          `json:"idempotentKey"`
	ProductType       string          `json:"productType"`
	ChannelCode       string          `json:"channelCode"`
	ActivityID        string          `json:"activityId"`
	RegionCode        string          `json:"regionCode"`
	TxnAmount         decimal.Decimal `json:"txnAmount" binding:"required"`
	OrderOriginAmount decimal.Decimal `json:"orderOriginAmount"`
	ChannelFeeAmount  decimal.Decimal `json:"channelFeeAmount"`
}

type ProfitSharingExecuteRequest struct {
	ProfitSharingPreviewRequest
	BizNo         string `json:"bizNo" binding:"required"`
	PayOrderNo    string `json:"payOrderNo"`
	IdempotentKey string `json:"idempotentKey"`
}

type SplitReverseRequest struct {
	OriginalSplitNo string          `json:"originalSplitNo" binding:"required"`
	RefundBizNo     string          `json:"refundBizNo" binding:"required"`
	RefundAmount    decimal.Decimal `json:"refundAmount"`
	FullRefund      bool            `json:"fullRefund"`
	IdempotentKey   string          `json:"idempotentKey"`
}

type DemoTransferRequest struct {
	FromAccountNo string          `json:"fromAccountNo" binding:"required"`
	ToAccountNo   string          `json:"toAccountNo" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	BizNo         string          `json:"bizNo" binding:"required"`
}

type VoucherActionRequest struct {
	Operator string `json:"operator"`
}

type ContractRenderRequest struct {
	Params map[string]string `json:"params"`
}
