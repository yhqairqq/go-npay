package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type PsRuleSubsidy struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	RuleSetID       uint            `gorm:"column:rule_set_id" json:"ruleSetId"`
	SubsidyCode     string          `gorm:"column:subsidy_code" json:"subsidyCode"`
	SubsidyName     string          `gorm:"column:subsidy_name" json:"subsidyName"`
	BearerType      string          `gorm:"column:bearer_type" json:"bearerType"`
	PlatformRatio   decimal.Decimal `gorm:"column:platform_ratio;type:decimal(5,2)" json:"platformRatio"`
	MerchantRatio   decimal.Decimal `gorm:"column:merchant_ratio;type:decimal(5,2)" json:"merchantRatio"`
	PlatformPartyID *uint           `gorm:"column:platform_party_id" json:"platformPartyId"`
	MerchantPartyID *uint           `gorm:"column:merchant_party_id" json:"merchantPartyId"`
	SeqNo           int             `gorm:"column:seq_no" json:"seqNo"`
	TxnCode         string          `gorm:"column:txn_code" json:"txnCode"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsRuleSubsidy) TableName() string { return "ps_rule_subsidy" }

type PsSplitOrder struct {
	ID               uint            `gorm:"primaryKey" json:"id"`
	SplitNo          string          `gorm:"column:split_no" json:"splitNo"`
	BookID           uint            `gorm:"column:book_id" json:"bookId"`
	BizNo            string          `gorm:"column:biz_no" json:"bizNo"`
	PayOrderNo       string          `gorm:"column:pay_order_no" json:"payOrderNo"`
	MerchantID       *uint           `gorm:"column:merchant_id" json:"merchantId"`
	RuleSetID        uint            `gorm:"column:rule_set_id" json:"ruleSetId"`
	RuleSetVersion   int             `gorm:"column:rule_set_version" json:"ruleSetVersion"`
	SnapshotID       *uint           `gorm:"column:snapshot_id" json:"snapshotId"`
	BaseAmountType   string          `gorm:"column:base_amount_type" json:"baseAmountType"`
	BaseAmount       decimal.Decimal `gorm:"column:base_amount;type:decimal(18,2)" json:"baseAmount"`
	DeductedAmount   decimal.Decimal `gorm:"column:deducted_amount;type:decimal(18,2)" json:"deductedAmount"`
	AllocatedAmount  decimal.Decimal `gorm:"column:allocated_amount;type:decimal(18,2)" json:"allocatedAmount"`
	SubsidyAmount    decimal.Decimal `gorm:"column:subsidy_amount;type:decimal(18,2)" json:"subsidyAmount"`
	TailDiffAmount   decimal.Decimal `gorm:"column:tail_diff_amount;type:decimal(18,2)" json:"tailDiffAmount"`
	Currency         string          `json:"currency"`
	ExecMode         string          `gorm:"column:exec_mode" json:"execMode"`
	Status           string          `json:"status"`
	IdempotentKey    string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	ErrorCode        string          `gorm:"column:error_code" json:"errorCode"`
	ErrorMsg         string          `gorm:"column:error_msg" json:"errorMsg"`
	AccountingStatus string          `gorm:"column:accounting_status" json:"accountingStatus"`
	VoucherID        *uint           `gorm:"column:voucher_id" json:"voucherId"`
	SplitAt          *time.Time      `gorm:"column:split_at" json:"splitAt"`
	CreatedAt        time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt        time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (PsSplitOrder) TableName() string { return "ps_split_order" }

type PsSplitSnapshot struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SplitOrderID uint      `gorm:"column:split_order_id" json:"splitOrderId"`
	RuleSetID    uint      `gorm:"column:rule_set_id" json:"ruleSetId"`
	VersionNo    int       `gorm:"column:version_no" json:"versionNo"`
	SnapshotJSON string    `gorm:"column:snapshot_json" json:"snapshotJson"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (PsSplitSnapshot) TableName() string { return "ps_split_snapshot" }

type PsSplitDetail struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	SplitOrderID      uint            `gorm:"column:split_order_id" json:"splitOrderId"`
	DetailNo          string          `gorm:"column:detail_no" json:"detailNo"`
	ExecPhase         string          `gorm:"column:exec_phase" json:"execPhase"`
	SeqNo             int             `gorm:"column:seq_no" json:"seqNo"`
	PartyID           *uint           `gorm:"column:party_id" json:"partyId"`
	PartyAccountID    *uint           `gorm:"column:party_account_id" json:"partyAccountId"`
	TargetAccountID   *uint           `gorm:"column:target_account_id" json:"targetAccountId"`
	DeductionCode     string          `gorm:"column:deduction_code" json:"deductionCode"`
	AllocType         string          `gorm:"column:alloc_type" json:"allocType"`
	CalcValueSnapshot decimal.Decimal `gorm:"column:calc_value_snapshot;type:decimal(18,6)" json:"calcValueSnapshot"`
	Amount            decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Direction         string          `json:"direction"`
	Status            string          `json:"status"`
	FailReason        string          `gorm:"column:fail_reason" json:"failReason"`
	ExecutedAt        *time.Time      `gorm:"column:executed_at" json:"executedAt"`
	CreatedAt         time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsSplitDetail) TableName() string { return "ps_split_detail" }

type PsTailDiffLog struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	SplitOrderID uint            `gorm:"column:split_order_id" json:"splitOrderId"`
	TailPartyID  uint            `gorm:"column:tail_party_id" json:"tailPartyId"`
	TailAmount   decimal.Decimal `gorm:"column:tail_amount;type:decimal(18,6)" json:"tailAmount"`
	Currency     string          `json:"currency"`
	AccountID    uint            `gorm:"column:account_id" json:"accountId"`
	CreatedAt    time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsTailDiffLog) TableName() string { return "ps_tail_diff_log" }

type PsSplitRefund struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	RefundNo        string          `gorm:"column:refund_no" json:"refundNo"`
	OriginalSplitID uint            `gorm:"column:original_split_id" json:"originalSplitId"`
	OriginalSplitNo string          `gorm:"column:original_split_no" json:"originalSplitNo"`
	RefundBizNo     string          `gorm:"column:refund_biz_no" json:"refundBizNo"`
	RefundType      string          `gorm:"column:refund_type" json:"refundType"`
	RefundAmount    decimal.Decimal `gorm:"column:refund_amount;type:decimal(18,2)" json:"refundAmount"`
	FeeRefundPolicy string          `gorm:"column:fee_refund_policy" json:"feeRefundPolicy"`
	Status          string          `json:"status"`
	SnapshotID      uint            `gorm:"column:snapshot_id" json:"snapshotId"`
	IdempotentKey   string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	ErrorMsg        string          `gorm:"column:error_msg" json:"errorMsg"`
	ReversedAt      *time.Time      `gorm:"column:reversed_at" json:"reversedAt"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsSplitRefund) TableName() string { return "ps_split_refund" }

type PsSplitRefundDetail struct {
	ID               uint            `gorm:"primaryKey" json:"id"`
	RefundID         uint            `gorm:"column:refund_id" json:"refundId"`
	OriginalDetailID uint            `gorm:"column:original_detail_id" json:"originalDetailId"`
	PartyID          uint            `gorm:"column:party_id" json:"partyId"`
	ReverseAmount    decimal.Decimal `gorm:"column:reverse_amount;type:decimal(18,2)" json:"reverseAmount"`
	Status           string          `json:"status"`
	FailReason       string          `gorm:"column:fail_reason" json:"failReason"`
	CreatedAt        time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsSplitRefundDetail) TableName() string { return "ps_split_refund_detail" }

type PsPartyAccount struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	PartyID           uint      `gorm:"column:party_id" json:"partyId"`
	BookID            uint      `gorm:"column:book_id" json:"bookId"`
	AccountID         *uint     `gorm:"column:account_id" json:"accountId"`
	ExternalAccountNo string    `gorm:"column:external_account_no" json:"externalAccountNo"`
	Currency          string    `json:"currency"`
	IsDefault         bool      `gorm:"column:is_default" json:"isDefault"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (PsPartyAccount) TableName() string { return "ps_party_account" }

type PsSplitSuspense struct {
	ID                  uint            `gorm:"primaryKey" json:"id"`
	SplitOrderID        *uint           `gorm:"column:split_order_id" json:"splitOrderId"`
	RefundID            *uint           `gorm:"column:refund_id" json:"refundId"`
	DetailID            *uint           `gorm:"column:detail_id" json:"detailId"`
	SuspenseType        string          `gorm:"column:suspense_type" json:"suspenseType"`
	Amount              decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	TransitionAccountID uint            `gorm:"column:transition_account_id" json:"transitionAccountId"`
	Status              string          `json:"status"`
	RetryCount          int             `gorm:"column:retry_count" json:"retryCount"`
	Remark              string          `json:"remark"`
	CreatedAt           time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt           time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (PsSplitSuspense) TableName() string { return "ps_split_suspense" }
