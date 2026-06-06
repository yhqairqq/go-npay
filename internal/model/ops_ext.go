package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type OpsMerchantAgreement struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	MerchantID        *uint      `gorm:"column:merchant_id" json:"merchantId"`
	BookID            uint       `gorm:"column:book_id" json:"bookId"`
	AgreementNo       string     `gorm:"column:agreement_no" json:"agreementNo"`
	AgreementType     string     `gorm:"column:agreement_type" json:"agreementType"`
	AgreementName     string     `gorm:"column:agreement_name" json:"agreementName"`
	Version           string     `json:"version"`
	IsTemplate        string     `gorm:"column:is_template" json:"isTemplate"`
	Status            string     `json:"status"`
	EffectiveDate     time.Time  `gorm:"column:effective_date;type:date" json:"effectiveDate"`
	ExpireDate        *time.Time `gorm:"column:expire_date;type:date" json:"expireDate"`
	SignedAt          *time.Time `gorm:"column:signed_at" json:"signedAt"`
	AutoRenew         string     `gorm:"column:auto_renew" json:"autoRenew"`
	RenewNoticeDays   int        `gorm:"column:renew_notice_days" json:"renewNoticeDays"`
	ParentAgreementID *uint      `gorm:"column:parent_agreement_id" json:"parentAgreementId"`
	Remark            string     `json:"remark"`
	CreatedAt         time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt         time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

func (OpsMerchantAgreement) TableName() string { return "ops_merchant_agreement" }

type OpsMerchantAgreementTerm struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AgreementID  uint      `gorm:"column:agreement_id" json:"agreementId"`
	TermCategory string    `gorm:"column:term_category" json:"termCategory"`
	TermCode     string    `gorm:"column:term_code" json:"termCode"`
	TermTitle    string    `gorm:"column:term_title" json:"termTitle"`
	TermContent  string    `gorm:"column:term_content" json:"termContent"`
	SortNo       int       `gorm:"column:sort_no" json:"sortNo"`
	RequiredFlag string    `gorm:"column:required_flag" json:"requiredFlag"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (OpsMerchantAgreementTerm) TableName() string { return "ops_merchant_agreement_term" }

type OpsMerchantSplitAgreement struct {
	ID                    uint            `gorm:"primaryKey" json:"id"`
	AgreementID           uint            `gorm:"column:agreement_id" json:"agreementId"`
	MerchantID            *uint           `gorm:"column:merchant_id" json:"merchantId"`
	MaxSplitRatio         decimal.Decimal `gorm:"column:max_split_ratio;type:decimal(8,6)" json:"maxSplitRatio"`
	PlatformServiceRate   decimal.Decimal `gorm:"column:platform_service_rate;type:decimal(8,6)" json:"platformServiceRate"`
	ChannelFeeRate        decimal.Decimal `gorm:"column:channel_fee_rate;type:decimal(8,6)" json:"channelFeeRate"`
	SplitSettleMode       string          `gorm:"column:split_settle_mode" json:"splitSettleMode"`
	SplitSettleCycle      string          `gorm:"column:split_settle_cycle" json:"splitSettleCycle"`
	SplitValidDays        int             `gorm:"column:split_valid_days" json:"splitValidDays"`
	MinSplitAmount        decimal.Decimal `gorm:"column:min_split_amount;type:decimal(18,2)" json:"minSplitAmount"`
	AllowCrossMerchant    string          `gorm:"column:allow_cross_merchant" json:"allowCrossMerchant"`
	RefundFeePolicy       string          `gorm:"column:refund_fee_policy" json:"refundFeePolicy"`
	CreatedAt             time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt             time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (OpsMerchantSplitAgreement) TableName() string { return "ops_merchant_split_agreement" }

type OpsMerchantWithdrawFee struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	AgreementID uint            `gorm:"column:agreement_id" json:"agreementId"`
	FeeType     string          `gorm:"column:fee_type" json:"feeType"`
	CalcType    string          `gorm:"column:calc_type" json:"calcType"`
	CalcValue   decimal.Decimal `gorm:"column:calc_value;type:decimal(18,6)" json:"calcValue"`
	MinFee      decimal.Decimal `gorm:"column:min_fee;type:decimal(18,2)" json:"minFee"`
	MaxFee      decimal.Decimal `gorm:"column:max_fee;type:decimal(18,2)" json:"maxFee"`
	CreatedAt   time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (OpsMerchantWithdrawFee) TableName() string { return "ops_merchant_withdraw_fee" }

type OpsContract struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	BookID          uint       `gorm:"column:book_id" json:"bookId"`
	ContractType    string     `gorm:"column:contract_type" json:"contractType"`
	ContractNo      string     `gorm:"column:contract_no" json:"contractNo"`
	ContractName    string     `gorm:"column:contract_name" json:"contractName"`
	MerchantID      *uint      `gorm:"column:merchant_id" json:"merchantId"`
	CustomerID      *uint      `gorm:"column:customer_id" json:"customerId"`
	ContractContent string     `gorm:"column:contract_content" json:"contractContent"`
	Params          string     `gorm:"column:params" json:"params"`
	Status          string     `json:"status"`
	Ext             string     `gorm:"column:ext" json:"ext"`
	EffectiveDate   *time.Time `gorm:"column:effective_date;type:date" json:"effectiveDate"`
	ExpireDate      *time.Time `gorm:"column:expire_date;type:date" json:"expireDate"`
	SignedAt        *time.Time `gorm:"column:signed_at" json:"signedAt"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

func (OpsContract) TableName() string { return "ops_contract" }
