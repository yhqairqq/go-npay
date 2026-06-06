package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type AccCustomerAccount struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	BookID       uint      `gorm:"column:book_id" json:"bookId"`
	AccountNo    string    `gorm:"column:account_no" json:"accountNo"`
	AccountName  string    `gorm:"column:account_name" json:"accountName"`
	SubjectID    uint      `gorm:"column:subject_id" json:"subjectId"`
	CustomerType string    `gorm:"column:customer_type" json:"customerType"`
	OwnerID      *uint     `gorm:"column:owner_id" json:"ownerId"`
	Currency     string    `json:"currency"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (AccCustomerAccount) TableName() string { return "acc_customer_account" }

type AccCustomerBalance struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	CustomerAccountID uint            `gorm:"column:customer_account_id" json:"customerAccountId"`
	AvailableBalance  decimal.Decimal `gorm:"column:available_balance;type:decimal(18,2)" json:"availableBalance"`
	FrozenBalance     decimal.Decimal `gorm:"column:frozen_balance;type:decimal(18,2)" json:"frozenBalance"`
	UpdatedAt         time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (AccCustomerBalance) TableName() string { return "acc_customer_balance" }

type AccCustomerAccountFlow struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	CustomerAccountID uint            `gorm:"column:customer_account_id" json:"customerAccountId"`
	AccountNo         string          `gorm:"column:account_no" json:"accountNo"`
	BookID            uint            `gorm:"column:book_id" json:"bookId"`
	AccountingDate    time.Time       `gorm:"column:accounting_date;type:date" json:"accountingDate"`
	FlowType          string          `gorm:"column:flow_type" json:"flowType"`
	SceneCode         string          `gorm:"column:scene_code" json:"sceneCode"`
	BizNo             string          `gorm:"column:biz_no" json:"bizNo"`
	IdempotentKey     string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	Direction         string          `json:"direction"`
	Amount            decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	AvailBefore       decimal.Decimal `gorm:"column:avail_before;type:decimal(18,2)" json:"availBefore"`
	AvailAfter        decimal.Decimal `gorm:"column:avail_after;type:decimal(18,2)" json:"availAfter"`
	FrozenBefore      decimal.Decimal `gorm:"column:frozen_before;type:decimal(18,2)" json:"frozenBefore"`
	FrozenAfter       decimal.Decimal `gorm:"column:frozen_after;type:decimal(18,2)" json:"frozenAfter"`
	FreezeID          *uint           `gorm:"column:freeze_id" json:"freezeId"`
	Currency          string          `json:"currency"`
	Summary           string          `json:"summary"`
	Status            string          `json:"status"`
	TransTime         time.Time       `gorm:"column:trans_time" json:"transTime"`
	CreatedAt         time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (AccCustomerAccountFlow) TableName() string { return "acc_customer_account_flow" }

type AccInternalAccount struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	BookID      uint            `gorm:"column:book_id" json:"bookId"`
	AccountNo   string          `gorm:"column:account_no" json:"accountNo"`
	AccountName string          `gorm:"column:account_name" json:"accountName"`
	SubjectID   uint            `gorm:"column:subject_id" json:"subjectId"`
	BalanceDir  string          `gorm:"column:balance_dir" json:"balanceDir"`
	Balance     decimal.Decimal `gorm:"type:decimal(18,2)" json:"balance"`
	Currency    string          `json:"currency"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (AccInternalAccount) TableName() string { return "acc_internal_account" }

type AccInternalAccountFlow struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	InternalAccountID uint            `gorm:"column:internal_account_id" json:"internalAccountId"`
	AccountNo         string          `gorm:"column:account_no" json:"accountNo"`
	BookID            uint            `gorm:"column:book_id" json:"bookId"`
	AccountingDate    time.Time       `gorm:"column:accounting_date;type:date" json:"accountingDate"`
	SceneCode         string          `gorm:"column:scene_code" json:"sceneCode"`
	BizNo             string          `gorm:"column:biz_no" json:"bizNo"`
	IdempotentKey     string          `gorm:"column:idempotent_key" json:"idempotentKey"`
	Direction         string          `json:"direction"`
	Amount            decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	BalanceBefore     decimal.Decimal `gorm:"column:balance_before;type:decimal(18,2)" json:"balanceBefore"`
	BalanceAfter      decimal.Decimal `gorm:"column:balance_after;type:decimal(18,2)" json:"balanceAfter"`
	Summary           string          `json:"summary"`
	Status            string          `json:"status"`
	TransTime         time.Time       `gorm:"column:trans_time" json:"transTime"`
	CreatedAt         time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (AccInternalAccountFlow) TableName() string { return "acc_internal_account_flow" }

type AccAccountFreeze struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	FreezeNo          string          `gorm:"column:freeze_no" json:"freezeNo"`
	CustomerAccountID uint            `gorm:"column:customer_account_id" json:"customerAccountId"`
	Amount            decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	RemainAmount      decimal.Decimal `gorm:"column:remain_amount;type:decimal(18,2)" json:"remainAmount"`
	FreezeType        string          `gorm:"column:freeze_type" json:"freezeType"`
	FreezeReason      string          `gorm:"column:freeze_reason" json:"freezeReason"`
	BizNo             string          `gorm:"column:biz_no" json:"bizNo"`
	Status            string          `json:"status"`
	CreatedAt         time.Time       `gorm:"column:created_at" json:"createdAt"`
	ReleasedAt        *time.Time      `gorm:"column:released_at" json:"releasedAt"`
}

func (AccAccountFreeze) TableName() string { return "acc_account_freeze" }
