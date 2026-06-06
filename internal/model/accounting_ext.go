package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type AcctVoucherEntry struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	VoucherID    uint            `gorm:"column:voucher_id" json:"voucherId"`
	LineNo       int             `gorm:"column:line_no" json:"lineNo"`
	SubjectID    uint            `gorm:"column:subject_id" json:"subjectId"`
	SubjectCode  string          `gorm:"column:subject_code" json:"subjectCode"`
	Summary      string          `json:"summary"`
	DebitAmount  decimal.Decimal `gorm:"column:debit_amount;type:decimal(18,2)" json:"debitAmount"`
	CreditAmount decimal.Decimal `gorm:"column:credit_amount;type:decimal(18,2)" json:"creditAmount"`
	CreatedAt    time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (AcctVoucherEntry) TableName() string { return "acct_voucher_entry" }

type AcctLedgerBalance struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	BookID        uint            `gorm:"column:book_id" json:"bookId"`
	PeriodYear    int             `gorm:"column:period_year" json:"periodYear"`
	PeriodMonth   int             `gorm:"column:period_month" json:"periodMonth"`
	SubjectID     uint            `gorm:"column:subject_id" json:"subjectId"`
	SubjectCode   string          `gorm:"column:subject_code" json:"subjectCode"`
	OpeningDebit  decimal.Decimal `gorm:"column:opening_debit;type:decimal(18,2)" json:"openingDebit"`
	OpeningCredit decimal.Decimal `gorm:"column:opening_credit;type:decimal(18,2)" json:"openingCredit"`
	PeriodDebit   decimal.Decimal `gorm:"column:period_debit;type:decimal(18,2)" json:"periodDebit"`
	PeriodCredit  decimal.Decimal `gorm:"column:period_credit;type:decimal(18,2)" json:"periodCredit"`
	ClosingDebit  decimal.Decimal `gorm:"column:closing_debit;type:decimal(18,2)" json:"closingDebit"`
	ClosingCredit decimal.Decimal `gorm:"column:closing_credit;type:decimal(18,2)" json:"closingCredit"`
	UpdatedAt     time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (AcctLedgerBalance) TableName() string { return "acct_ledger_balance" }

type AcctAccountingTemplate struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	BookID       uint      `gorm:"column:book_id" json:"bookId"`
	TemplateCode string    `gorm:"column:template_code" json:"templateCode"`
	TemplateName string    `gorm:"column:template_name" json:"templateName"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (AcctAccountingTemplate) TableName() string { return "acct_accounting_template" }

type AcctAccountingTemplateLine struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TemplateID    uint      `gorm:"column:template_id" json:"templateId"`
	LineNo        int       `gorm:"column:line_no" json:"lineNo"`
	DcFlag        string    `gorm:"column:dc_flag" json:"dcFlag"`
	AccountRole   string    `gorm:"column:account_role" json:"accountRole"`
	SubjectRole   string    `gorm:"column:subject_role" json:"subjectRole"`
	AmountExpr    string    `gorm:"column:amount_expr" json:"amountExpr"`
	ConditionExpr string    `gorm:"column:condition_expr" json:"conditionExpr"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (AcctAccountingTemplateLine) TableName() string { return "acct_accounting_template_line" }

type AcctSubjectRoleMapping struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BookID      uint      `gorm:"column:book_id" json:"bookId"`
	SubjectRole string    `gorm:"column:subject_role" json:"subjectRole"`
	SceneCode   string    `gorm:"column:scene_code" json:"sceneCode"`
	ChannelCode string    `gorm:"column:channel_code" json:"channelCode"`
	SubjectID   uint      `gorm:"column:subject_id" json:"subjectId"`
	Priority    int       `json:"priority"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (AcctSubjectRoleMapping) TableName() string { return "acct_subject_role_mapping" }

type AcctRoleAccountRegistry struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	BookID            uint      `gorm:"column:book_id" json:"bookId"`
	AccountRole       string    `gorm:"column:account_role" json:"accountRole"`
	ChannelCode       string    `gorm:"column:channel_code" json:"channelCode"`
	InternalAccountID uint      `gorm:"column:internal_account_id" json:"internalAccountId"`
	AccountNo         string    `gorm:"column:account_no" json:"accountNo"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (AcctRoleAccountRegistry) TableName() string { return "acct_role_account_registry" }

type AcctPeriod struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	BookID      uint       `gorm:"column:book_id" json:"bookId"`
	PeriodYear  int        `gorm:"column:period_year" json:"periodYear"`
	PeriodMonth int        `gorm:"column:period_month" json:"periodMonth"`
	StartDate   time.Time  `gorm:"column:start_date;type:date" json:"startDate"`
	EndDate     time.Time  `gorm:"column:end_date;type:date" json:"endDate"`
	Status      string     `json:"status"`
	ClosedAt    *time.Time `gorm:"column:closed_at" json:"closedAt"`
}

func (AcctPeriod) TableName() string { return "acct_period" }

type AcctAuditLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookID    uint      `gorm:"column:book_id" json:"bookId"`
	BizType   string    `gorm:"column:biz_type" json:"bizType"`
	BizID     uint      `gorm:"column:biz_id" json:"bizId"`
	Action    string    `json:"action"`
	Operator  string    `json:"operator"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (AcctAuditLog) TableName() string { return "acct_audit_log" }

type OpsSceneCode struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	SceneCode  string    `gorm:"column:scene_code" json:"sceneCode"`
	SceneName  string    `gorm:"column:scene_name" json:"sceneName"`
	BizType    string    `gorm:"column:biz_type" json:"bizType"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (OpsSceneCode) TableName() string { return "ops_scene_code" }

type DemoAccount struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	AccountNo     string          `gorm:"column:account_no" json:"accountNo"`
	Balance       decimal.Decimal `gorm:"type:decimal(18,2)" json:"balance"`
	FrozenBalance decimal.Decimal `gorm:"column:frozen_balance;type:decimal(18,2)" json:"frozenBalance"`
	Status        string          `json:"status"`
	Version       int64           `json:"version"`
	CreatedAt     time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt     time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (DemoAccount) TableName() string { return "demo_account" }

type DemoMqLocalTx struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TxNo        string    `gorm:"column:tx_no" json:"txNo"`
	State       string    `json:"state"`
	MessageBody string    `gorm:"column:message_body" json:"messageBody"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (DemoMqLocalTx) TableName() string { return "demo_mq_local_tx" }
