package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type PayOrder struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	PayOrderNo        string          `gorm:"column:pay_order_no" json:"payOrderNo"`
	MerchantID        uint            `gorm:"column:merchant_id" json:"merchantId"`
	MerchantOrderNo   string          `gorm:"column:merchant_order_no" json:"merchantOrderNo"`
	TradeOrderNo      string          `gorm:"column:trade_order_no" json:"tradeOrderNo"`
	BookID            uint            `gorm:"column:book_id" json:"bookId"`
	PayerAccountID    uint            `gorm:"column:payer_account_id" json:"payerAccountId"`
	PayeeAccountID    uint            `gorm:"column:payee_account_id" json:"payeeAccountId"`
	SceneCode         string          `gorm:"column:scene_code" json:"sceneCode"`
	ChannelCode       string          `gorm:"column:channel_code" json:"channelCode"`
	FundSource        string          `gorm:"column:fund_source" json:"fundSource"`
	MerchantChannelID *uint           `gorm:"column:merchant_channel_id" json:"merchantChannelId"`
	Amount            decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Currency          string          `json:"currency"`
	Subject           string          `json:"subject"`
	PayMode           string          `gorm:"column:pay_mode" json:"payMode"`
	ClientType        string          `gorm:"column:client_type" json:"clientType"`
	Status            string          `json:"status"`
	ChannelTradeNo    string          `gorm:"column:channel_trade_no" json:"channelTradeNo"`
	PayCredential     string          `gorm:"column:pay_credential" json:"payCredential"`
	IdempotentKey     string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	ErrorCode         string          `gorm:"column:error_code" json:"errorCode"`
	ErrorMsg          string          `gorm:"column:error_msg" json:"errorMsg"`
	PaidAt            *time.Time      `gorm:"column:paid_at" json:"paidAt"`
	ExpiredAt         *time.Time      `gorm:"column:expired_at" json:"expiredAt"`
	CreatedAt         time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt         time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (PayOrder) TableName() string { return "pay_order" }

type RefundOrder struct {
	ID               uint            `gorm:"primaryKey" json:"id"`
	RefundOrderNo    string          `gorm:"column:refund_order_no" json:"refundOrderNo"`
	PayOrderNo       string          `gorm:"column:pay_order_no" json:"payOrderNo"`
	MerchantID       uint            `gorm:"column:merchant_id" json:"merchantId"`
	MerchantRefundNo string          `gorm:"column:merchant_refund_no" json:"merchantRefundNo"`
	Amount           decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Reason           string          `json:"reason"`
	Status           string          `json:"status"`
	ChannelRefundNo  string          `gorm:"column:channel_refund_no" json:"channelRefundNo"`
	IdempotentKey    string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	RefundedAt       *time.Time      `gorm:"column:refunded_at" json:"refundedAt"`
	CreatedAt        time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (RefundOrder) TableName() string { return "refund_order" }

type TradeOrder struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	TradeOrderNo    string          `gorm:"column:trade_order_no" json:"tradeOrderNo"`
	MerchantID      uint            `gorm:"column:merchant_id" json:"merchantId"`
	MerchantOrderNo string          `gorm:"column:merchant_order_no" json:"merchantOrderNo"`
	BookID          uint            `gorm:"column:book_id" json:"bookId"`
	PayerAccountID  uint            `gorm:"column:payer_account_id" json:"payerAccountId"`
	PayeeAccountID  uint            `gorm:"column:payee_account_id" json:"payeeAccountId"`
	SceneCode       string          `gorm:"column:scene_code" json:"sceneCode"`
	Amount          decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Currency        string          `json:"currency"`
	Subject         string          `json:"subject"`
	ClientType      string          `gorm:"column:client_type" json:"clientType"`
	Status          string          `json:"status"`
	PayOrderNo      string          `gorm:"column:pay_order_no" json:"payOrderNo"`
	ExpiredAt       *time.Time      `gorm:"column:expired_at" json:"expiredAt"`
	PaidAt          *time.Time      `gorm:"column:paid_at" json:"paidAt"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (TradeOrder) TableName() string { return "trade_order" }

type CashierSession struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	SessionToken string     `gorm:"column:session_token" json:"sessionToken"`
	TradeOrderNo string     `gorm:"column:trade_order_no" json:"tradeOrderNo"`
	ClientType   string     `gorm:"column:client_type" json:"clientType"`
	Status       string     `json:"status"`
	PayOrderNo   string     `gorm:"column:pay_order_no" json:"payOrderNo"`
	ExpiredAt    time.Time  `gorm:"column:expired_at" json:"expiredAt"`
	CreatedAt    time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

func (CashierSession) TableName() string { return "cashier_session" }

type ClrClearingBatch struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	BatchNo      string          `gorm:"column:batch_no" json:"batchNo"`
	BookID       uint            `gorm:"column:book_id" json:"bookId"`
	ClearingDate time.Time       `gorm:"column:clearing_date;type:date" json:"clearingDate"`
	TotalCount   int             `gorm:"column:total_count" json:"totalCount"`
	TotalAmount  decimal.Decimal `gorm:"column:total_amount;type:decimal(18,2)" json:"totalAmount"`
	Status       string          `json:"status"`
	CreatedAt    time.Time       `gorm:"column:created_at" json:"createdAt"`
	CompletedAt  *time.Time      `gorm:"column:completed_at" json:"completedAt"`
}

func (ClrClearingBatch) TableName() string { return "clr_clearing_batch" }

type ClrSettlementOrder struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	SettlementNo    string          `gorm:"column:settlement_no" json:"settlementNo"`
	BatchID         uint            `gorm:"column:batch_id" json:"batchId"`
	PayerAccountID  uint            `gorm:"column:payer_account_id" json:"payerAccountId"`
	PayeeAccountID  uint            `gorm:"column:payee_account_id" json:"payeeAccountId"`
	Amount          decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Currency        string          `json:"currency"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
	SettledAt       *time.Time      `gorm:"column:settled_at" json:"settledAt"`
}

func (ClrSettlementOrder) TableName() string { return "clr_settlement_order" }

type OpsMerchant struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	MerchantCode string    `gorm:"column:merchant_code" json:"merchantCode"`
	MerchantName string    `gorm:"column:merchant_name" json:"merchantName"`
	BookID       uint      `gorm:"column:book_id" json:"bookId"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (OpsMerchant) TableName() string { return "ops_merchant" }

type AcctBook struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	BookCode   string    `gorm:"column:book_code" json:"bookCode"`
	BookName   string    `gorm:"column:book_name" json:"bookName"`
	Currency   string    `json:"currency"`
	FiscalYear int       `gorm:"column:fiscal_year" json:"fiscalYear"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (AcctBook) TableName() string { return "acct_book" }

type AcctSubject struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BookID      uint      `gorm:"column:book_id" json:"bookId"`
	SubjectCode string    `gorm:"column:subject_code" json:"subjectCode"`
	SubjectName string    `gorm:"column:subject_name" json:"subjectName"`
	ParentID    uint      `gorm:"column:parent_id" json:"parentId"`
	SubjectType string    `gorm:"column:subject_type" json:"subjectType"`
	BalanceDir  string    `gorm:"column:balance_dir" json:"balanceDir"`
	LevelNum    int       `gorm:"column:level_num" json:"levelNum"`
	IsLeaf      string    `gorm:"column:is_leaf" json:"isLeaf"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (AcctSubject) TableName() string { return "acct_subject" }

type AcctVoucher struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	BookID         uint            `gorm:"column:book_id" json:"bookId"`
	VoucherNo      string          `gorm:"column:voucher_no" json:"voucherNo"`
	VoucherDate    time.Time       `gorm:"column:voucher_date;type:date" json:"voucherDate"`
	PeriodYear     int             `gorm:"column:period_year" json:"periodYear"`
	PeriodMonth    int             `gorm:"column:period_month" json:"periodMonth"`
	VoucherType    string          `gorm:"column:voucher_type" json:"voucherType"`
	Summary        string          `json:"summary"`
	TotalDebit     decimal.Decimal `gorm:"column:total_debit;type:decimal(18,2)" json:"totalDebit"`
	TotalCredit    decimal.Decimal `gorm:"column:total_credit;type:decimal(18,2)" json:"totalCredit"`
	Status         string          `json:"status"`
	Maker          string          `json:"maker"`
	Reviewer       string          `json:"reviewer"`
	Poster         string          `json:"poster"`
	SubmittedAt    *time.Time      `gorm:"column:submitted_at" json:"submittedAt"`
	ApprovedAt     *time.Time      `gorm:"column:approved_at" json:"approvedAt"`
	PostedAt       *time.Time      `gorm:"column:posted_at" json:"postedAt"`
	IdempotentKey  string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	SourceBizNo    string          `gorm:"column:source_biz_no" json:"sourceBizNo"`
	CreatedAt      time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt      time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (AcctVoucher) TableName() string { return "acct_voucher" }

type AcctPostingBuffer struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	BookID        uint      `gorm:"column:book_id" json:"bookId"`
	AccountFlowID uint      `gorm:"column:account_flow_id" json:"accountFlowId"`
	SceneCode     string    `gorm:"column:scene_code" json:"sceneCode"`
	BizNo         string    `gorm:"column:biz_no" json:"bizNo"`
	PayloadJSON   string    `gorm:"column:payload_json" json:"payloadJson"`
	PostingMode   string    `gorm:"column:posting_mode" json:"postingMode"`
	Status        string      `json:"status"`
	ErrorMsg      string    `gorm:"column:error_msg" json:"errorMsg"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"createdAt"`
	ProcessedAt   *time.Time `gorm:"column:processed_at" json:"processedAt"`
}

func (AcctPostingBuffer) TableName() string { return "acct_posting_buffer" }

type AcctAccountingRule struct {
	ID                      uint   `gorm:"primaryKey" json:"id"`
	BookID                  uint   `gorm:"column:book_id" json:"bookId"`
	SceneCode               string `gorm:"column:scene_code" json:"sceneCode"`
	EventCode               string `gorm:"column:event_code" json:"eventCode"`
	ChannelCode             string `gorm:"column:channel_code" json:"channelCode"`
	FundSource              string `gorm:"column:fund_source" json:"fundSource"`
	TemplateID              uint   `gorm:"column:template_id" json:"templateId"`
	PostingMode             string `gorm:"column:posting_mode" json:"postingMode"`
	PostingTrigger          string `gorm:"column:posting_trigger" json:"postingTrigger"`
	PostingTriggerDirection string `gorm:"column:posting_trigger_direction" json:"postingTriggerDirection"`
	Priority                int    `json:"priority"`
	Status                  string `json:"status"`
}

func (AcctAccountingRule) TableName() string { return "acct_accounting_rule" }

type ChnChannel struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	ChannelCode string `gorm:"column:channel_code" json:"channelCode"`
	ChannelName string `gorm:"column:channel_name" json:"channelName"`
	AdapterBean string `gorm:"column:adapter_bean" json:"adapterBean"`
	Status      string `json:"status"`
}

func (ChnChannel) TableName() string { return "chn_channel" }

type ChnMerchantChannel struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	MerchantID  uint   `gorm:"column:merchant_id" json:"merchantId"`
	ChannelCode string `gorm:"column:channel_code" json:"channelCode"`
	ConfigJSON  string `gorm:"column:config_json" json:"configJson"`
	Status      string `json:"status"`
}

func (ChnMerchantChannel) TableName() string { return "chn_merchant_channel" }

type ChnNotifyRecord struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ChannelCode string   `gorm:"column:channel_code" json:"channelCode"`
	NotifyID   string    `gorm:"column:notify_id" json:"notifyId"`
	PayOrderNo string    `gorm:"column:pay_order_no" json:"payOrderNo"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (ChnNotifyRecord) TableName() string { return "chn_notify_record" }
