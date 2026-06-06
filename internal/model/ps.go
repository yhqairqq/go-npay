package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type PsParty struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	BookID             uint      `gorm:"column:book_id" json:"bookId"`
	PartyCode          string    `gorm:"column:party_code" json:"partyCode"`
	PartyName          string    `gorm:"column:party_name" json:"partyName"`
	PartyType          string    `gorm:"column:party_type" json:"partyType"`
	AccountBindType    string    `gorm:"column:account_bind_type" json:"accountBindType"`
	SettlementMode     string    `gorm:"column:settlement_mode" json:"settlementMode"`
	AllowAdvance       bool      `gorm:"column:allow_advance" json:"allowAdvance"`
	AllowFreeze        bool      `gorm:"column:allow_freeze" json:"allowFreeze"`
	TailDiffAccountID  *uint     `gorm:"column:tail_diff_account_id" json:"tailDiffAccountId"`
	Status             string    `json:"status"`
	Remark             string    `json:"remark"`
	CreatedAt          time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt          time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (PsParty) TableName() string { return "ps_party" }

type PsRuleSet struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	BookID          uint            `gorm:"column:book_id" json:"bookId"`
	RuleSetCode     string          `gorm:"column:rule_set_code" json:"ruleSetCode"`
	RuleSetName     string          `gorm:"column:rule_set_name" json:"ruleSetName"`
	VersionNo       int             `gorm:"column:version_no" json:"versionNo"`
	BaseAmountType  string          `gorm:"column:base_amount_type" json:"baseAmountType"`
	RoutePriority   int             `gorm:"column:route_priority" json:"routePriority"`
	RuleLevel       string          `gorm:"column:rule_level" json:"ruleLevel"`
	EffectiveFrom   time.Time       `gorm:"column:effective_from" json:"effectiveFrom"`
	EffectiveTo     *time.Time      `gorm:"column:effective_to" json:"effectiveTo"`
	PercentSumLimit decimal.Decimal `gorm:"column:percent_sum_limit;type:decimal(5,2)" json:"percentSumLimit"`
	TailPartyID     *uint           `gorm:"column:tail_party_id" json:"tailPartyId"`
	SceneCode       string          `gorm:"column:scene_code" json:"sceneCode"`
	Status          string          `json:"status"`
	Remark          string          `json:"remark"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       time.Time       `gorm:"column:updated_at" json:"updatedAt"`
	PublishedAt     *time.Time      `gorm:"column:published_at" json:"publishedAt"`
}

func (PsRuleSet) TableName() string { return "ps_rule_set" }

type PsRuleRoute struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	RuleSetID      uint      `gorm:"column:rule_set_id" json:"ruleSetId"`
	MerchantID     *uint     `gorm:"column:merchant_id" json:"merchantId"`
	ProductType    string    `gorm:"column:product_type" json:"productType"`
	ChannelCode    string    `gorm:"column:channel_code" json:"channelCode"`
	ActivityID     string    `gorm:"column:activity_id" json:"activityId"`
	RegionCode     string    `gorm:"column:region_code" json:"regionCode"`
	MatchPriority  int       `gorm:"column:match_priority" json:"matchPriority"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (PsRuleRoute) TableName() string { return "ps_rule_route" }

type PsRuleDeduction struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	RuleSetID       uint            `gorm:"column:rule_set_id" json:"ruleSetId"`
	SeqNo           int             `gorm:"column:seq_no" json:"seqNo"`
	DeductionCode   string          `gorm:"column:deduction_code" json:"deductionCode"`
	DeductionName   string          `gorm:"column:deduction_name" json:"deductionName"`
	CalcType        string          `gorm:"column:calc_type" json:"calcType"`
	CalcValue       decimal.Decimal `gorm:"column:calc_value;type:decimal(18,6)" json:"calcValue"`
	BaseAmountType  string          `gorm:"column:base_amount_type" json:"baseAmountType"`
	CapPerOrder     decimal.Decimal `gorm:"column:cap_per_order;type:decimal(18,2)" json:"capPerOrder"`
	FloorPerOrder   decimal.Decimal `gorm:"column:floor_per_order;type:decimal(18,2)" json:"floorPerOrder"`
	ReceiverPartyID uint            `gorm:"column:receiver_party_id" json:"receiverPartyId"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsRuleDeduction) TableName() string { return "ps_rule_deduction" }

type PsRuleAllocation struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	RuleSetID       uint            `gorm:"column:rule_set_id" json:"ruleSetId"`
	SeqNo           int             `gorm:"column:seq_no" json:"seqNo"`
	PartyID         uint            `gorm:"column:party_id" json:"partyId"`
	AllocType       string          `gorm:"column:alloc_type" json:"allocType"`
	CalcValue       decimal.Decimal `gorm:"column:calc_value;type:decimal(18,6)" json:"calcValue"`
	PercentOfRemain bool            `gorm:"column:percent_of_remain" json:"percentOfRemain"`
	CapPerOrder     decimal.Decimal `gorm:"column:cap_per_order;type:decimal(18,2)" json:"capPerOrder"`
	FloorPerOrder   decimal.Decimal `gorm:"column:floor_per_order;type:decimal(18,2)" json:"floorPerOrder"`
	PrecisionScale  int32           `gorm:"column:precision_scale" json:"precisionScale"`
	PrecisionMode   string          `gorm:"column:precision_mode" json:"precisionMode"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsRuleAllocation) TableName() string { return "ps_rule_allocation" }

type PsRuleTier struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	RuleSetID     uint            `gorm:"column:rule_set_id" json:"ruleSetId"`
	AllocationID  *uint           `gorm:"column:allocation_id" json:"allocationId"`
	TierType      string          `gorm:"column:tier_type" json:"tierType"`
	AmountMin     decimal.Decimal `gorm:"column:amount_min;type:decimal(18,2)" json:"amountMin"`
	AmountMax     *decimal.Decimal `gorm:"column:amount_max;type:decimal(18,2)" json:"amountMax"`
	CalcType      string          `gorm:"column:calc_type" json:"calcType"`
	CalcValue     decimal.Decimal `gorm:"column:calc_value;type:decimal(18,6)" json:"calcValue"`
	SeqNo         int             `gorm:"column:seq_no" json:"seqNo"`
	Status        string          `json:"status"`
	CreatedAt     time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (PsRuleTier) TableName() string { return "ps_rule_tier" }

type PsMonthlyVolume struct {
	ID                     uint            `gorm:"primaryKey" json:"id"`
	BookID                 uint            `gorm:"column:book_id" json:"bookId"`
	MerchantID             uint            `gorm:"column:merchant_id" json:"merchantId"`
	PartyID                *uint           `gorm:"column:party_id" json:"partyId"`
	VolumeMonth            string          `gorm:"column:volume_month" json:"volumeMonth"`
	CumulativeAmount       decimal.Decimal `gorm:"column:cumulative_amount;type:decimal(18,2)" json:"cumulativeAmount"`
	CumulativeOrderCount   int             `gorm:"column:cumulative_order_count" json:"cumulativeOrderCount"`
	UpdatedAt              time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (PsMonthlyVolume) TableName() string { return "ps_monthly_volume" }

type PsRuleValidateLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RuleSetID    uint      `gorm:"column:rule_set_id" json:"ruleSetId"`
	ValidateType string    `gorm:"column:validate_type" json:"validateType"`
	Passed       bool      `gorm:"column:passed" json:"passed"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (PsRuleValidateLog) TableName() string { return "ps_rule_validate_log" }
