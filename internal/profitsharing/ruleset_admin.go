package profitsharing

import (
	"context"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type AllocationItem struct {
	Allocation model.PsRuleAllocation `json:"allocation"`
	Tiers      []model.PsRuleTier     `json:"tiers"`
}

type RuleSetSaveRequest struct {
	RuleSet         model.PsRuleSet          `json:"ruleSet"`
	Routes          []model.PsRuleRoute      `json:"routes"`
	Deductions      []model.PsRuleDeduction  `json:"deductions"`
	AllocationItems []AllocationItem         `json:"allocationItems"`
	Subsidies       []model.PsRuleSubsidy    `json:"subsidies"`
}

func (s *Service) GetRuleSetFull(ctx context.Context, id uint) (*RuleSetSaveRequest, error) {
	var rs model.PsRuleSet
	if err := s.db.WithContext(ctx).First(&rs, id).Error; err != nil {
		return nil, err
	}
	var routes []model.PsRuleRoute
	var deductions []model.PsRuleDeduction
	var allocations []model.PsRuleAllocation
	var tiers []model.PsRuleTier
	var subsidies []model.PsRuleSubsidy
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Find(&routes)
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Order("seq_no").Find(&deductions)
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Order("seq_no").Find(&allocations)
	s.db.WithContext(ctx).Where("rule_set_id = ?", id).Order("seq_no").Find(&subsidies)
	var allocIDs []uint
	for _, a := range allocations {
		allocIDs = append(allocIDs, a.ID)
	}
	if len(allocIDs) > 0 {
		s.db.WithContext(ctx).Where("allocation_id IN ?", allocIDs).Order("seq_no").Find(&tiers)
	}
	items := make([]AllocationItem, 0, len(allocations))
	for _, a := range allocations {
		item := AllocationItem{Allocation: a}
		for _, t := range tiers {
			if t.AllocationID != nil && *t.AllocationID == a.ID {
				item.Tiers = append(item.Tiers, t)
			}
		}
		items = append(items, item)
	}
	return &RuleSetSaveRequest{
		RuleSet: rs, Routes: routes, Deductions: deductions,
		AllocationItems: items, Subsidies: subsidies,
	}, nil
}

func (s *Service) SaveRuleSetFull(ctx context.Context, req *RuleSetSaveRequest) (*model.PsRuleSet, error) {
	rs := req.RuleSet
	applyRuleSetDefaults(&rs)
	if rs.BookID == 0 || rs.RuleSetCode == "" || rs.RuleSetName == "" {
		return nil, common.NewBizError(400, "bookId/ruleSetCode/ruleSetName 不能为空")
	}

	if rs.ID == 0 {
		rs.Status = "DRAFT"
		if err := s.db.WithContext(ctx).Create(&rs).Error; err != nil {
			return nil, err
		}
	} else {
		var existing model.PsRuleSet
		if err := s.db.WithContext(ctx).First(&existing, rs.ID).Error; err != nil {
			return nil, err
		}
		if existing.Status != "DRAFT" {
			return nil, common.NewBizError(400, "仅 DRAFT 状态可编辑")
		}
		if err := s.db.WithContext(ctx).Save(&rs).Error; err != nil {
			return nil, err
		}
		if err := s.deleteRuleSetChildren(ctx, rs.ID); err != nil {
			return nil, err
		}
	}
	if err := s.saveRuleSetChildren(ctx, rs.ID, req); err != nil {
		return nil, err
	}
	return &rs, nil
}

func applyRuleSetDefaults(rs *model.PsRuleSet) {
	if rs.VersionNo == 0 {
		rs.VersionNo = 1
	}
	if rs.BaseAmountType == "" {
		rs.BaseAmountType = "TXN_FULL"
	}
	if rs.RoutePriority == 0 {
		rs.RoutePriority = 100
	}
	if rs.RuleLevel == "" {
		rs.RuleLevel = "DEFAULT"
	}
	if rs.PercentSumLimit.IsZero() {
		rs.PercentSumLimit = decimal.NewFromInt(100)
	}
	if rs.EffectiveFrom.IsZero() {
		rs.EffectiveFrom = timeNow()
	}
	if rs.Status == "" {
		rs.Status = "DRAFT"
	}
}

func (s *Service) deleteRuleSetChildren(ctx context.Context, ruleSetID uint) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tx.Where("rule_set_id = ?", ruleSetID).Delete(&model.PsRuleTier{})
		tx.Where("rule_set_id = ?", ruleSetID).Delete(&model.PsRuleAllocation{})
		tx.Where("rule_set_id = ?", ruleSetID).Delete(&model.PsRuleDeduction{})
		tx.Where("rule_set_id = ?", ruleSetID).Delete(&model.PsRuleRoute{})
		tx.Where("rule_set_id = ?", ruleSetID).Delete(&model.PsRuleSubsidy{})
		return nil
	})
}

func (s *Service) saveRuleSetChildren(ctx context.Context, ruleSetID uint, req *RuleSetSaveRequest) error {
	for i := range req.Routes {
		req.Routes[i].ID = 0
		req.Routes[i].RuleSetID = ruleSetID
		if req.Routes[i].MatchPriority == 0 {
			req.Routes[i].MatchPriority = 100
		}
		if req.Routes[i].Status == "" {
			req.Routes[i].Status = "ACTIVE"
		}
		if err := s.db.WithContext(ctx).Create(&req.Routes[i]).Error; err != nil {
			return err
		}
	}
	for i := range req.Deductions {
		req.Deductions[i].ID = 0
		req.Deductions[i].RuleSetID = ruleSetID
		if req.Deductions[i].Status == "" {
			req.Deductions[i].Status = "ACTIVE"
		}
		if err := s.db.WithContext(ctx).Create(&req.Deductions[i]).Error; err != nil {
			return err
		}
	}
	for _, item := range req.AllocationItems {
		a := item.Allocation
		a.ID = 0
		a.RuleSetID = ruleSetID
		if a.Status == "" {
			a.Status = "ACTIVE"
		}
		if a.PrecisionScale == 0 {
			a.PrecisionScale = 2
		}
		if a.PrecisionMode == "" {
			a.PrecisionMode = "HALF_UP"
		}
		if err := s.db.WithContext(ctx).Create(&a).Error; err != nil {
			return err
		}
		for j := range item.Tiers {
			item.Tiers[j].ID = 0
			item.Tiers[j].RuleSetID = ruleSetID
			aid := a.ID
			item.Tiers[j].AllocationID = &aid
			if item.Tiers[j].CalcType == "" {
				item.Tiers[j].CalcType = "PERCENT"
			}
			if item.Tiers[j].Status == "" {
				item.Tiers[j].Status = "ACTIVE"
			}
			if item.Tiers[j].SeqNo == 0 {
				item.Tiers[j].SeqNo = 1
			}
			if err := s.db.WithContext(ctx).Create(&item.Tiers[j]).Error; err != nil {
				return err
			}
		}
	}
	for i := range req.Subsidies {
		req.Subsidies[i].ID = 0
		req.Subsidies[i].RuleSetID = ruleSetID
		if req.Subsidies[i].Status == "" {
			req.Subsidies[i].Status = "ACTIVE"
		}
		if req.Subsidies[i].SeqNo == 0 {
			req.Subsidies[i].SeqNo = 900
		}
		if err := s.db.WithContext(ctx).Create(&req.Subsidies[i]).Error; err != nil {
			return err
		}
	}
	return nil
}
