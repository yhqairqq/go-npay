package common

import (
	"time"

	"github.com/shopspring/decimal"
)

type AccountTransactionEvent struct {
	FlowID         uint            `json:"flowId"`
	AccountID      uint            `json:"accountId"`
	AccountNo      string          `json:"accountNo"`
	BookID         uint            `json:"bookId"`
	SceneCode      string          `json:"sceneCode"`
	BizNo          string          `json:"bizNo"`
	IdempotentKey  string          `json:"idempotentKey"`
	Direction      string          `json:"direction"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	Summary        string          `json:"summary"`
	TransTime      time.Time       `json:"transTime"`
	AccountingDate time.Time       `json:"accountingDate"`
	AvailBefore    decimal.Decimal `json:"availBefore"`
	AvailAfter     decimal.Decimal `json:"availAfter"`
	FrozenBefore   decimal.Decimal `json:"frozenBefore"`
	FrozenAfter    decimal.Decimal `json:"frozenAfter"`
	AccountType    string          `json:"accountType"`
	ChannelCode    string          `json:"channelCode"`
	PayerAccountID *uint           `json:"payerAccountId,omitempty"`
	PayeeAccountID *uint           `json:"payeeAccountId,omitempty"`
	FundSource     string          `json:"fundSource"`
	EventCode      string          `json:"eventCode"`
}
