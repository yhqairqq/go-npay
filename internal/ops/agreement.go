package ops

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"gorm.io/gorm"
)

var placeholderRe = regexp.MustCompile(`#([a-zA-Z0-9_]+):([^#]+)#`)

type AgreementDetail struct {
	Agreement model.OpsMerchantAgreement       `json:"agreement"`
	Terms     []model.OpsMerchantAgreementTerm `json:"terms"`
	Split     *model.OpsMerchantSplitAgreement `json:"split,omitempty"`
}

func (s *Service) ListAgreements(ctx context.Context, bookID uint, merchantID *uint, agreementType string) ([]model.OpsMerchantAgreement, error) {
	q := s.db.WithContext(ctx).Where("book_id = ?", bookID)
	if merchantID != nil {
		q = q.Where("merchant_id = ?", *merchantID)
	}
	if agreementType != "" {
		q = q.Where("agreement_type = ?", agreementType)
	}
	var list []model.OpsMerchantAgreement
	return list, q.Order("id desc").Find(&list).Error
}

func (s *Service) GetAgreementDetail(ctx context.Context, id uint) (*AgreementDetail, error) {
	var ag model.OpsMerchantAgreement
	if err := s.db.WithContext(ctx).First(&ag, id).Error; err != nil {
		return nil, err
	}
	var terms []model.OpsMerchantAgreementTerm
	s.db.WithContext(ctx).Where("agreement_id = ?", id).Order("sort_no").Find(&terms)
	var split model.OpsMerchantSplitAgreement
	var splitPtr *model.OpsMerchantSplitAgreement
	if err := s.db.WithContext(ctx).Where("agreement_id = ?", id).First(&split).Error; err == nil {
		splitPtr = &split
	}
	return &AgreementDetail{Agreement: ag, Terms: terms, Split: splitPtr}, nil
}

func (s *Service) GetEffectiveAgreement(ctx context.Context, bookID, merchantID uint, agreementType string, at time.Time) (*model.OpsMerchantAgreement, error) {
	if at.IsZero() {
		at = time.Now()
	}
	var ag model.OpsMerchantAgreement
	err := s.db.WithContext(ctx).
		Where("book_id = ? AND merchant_id = ? AND agreement_type = ? AND status = 'ACTIVE'", bookID, merchantID, agreementType).
		Where("effective_date <= ? AND (expire_date IS NULL OR expire_date >= ?)", at, at).
		Order("effective_date desc").First(&ag).Error
	if err != nil {
		return nil, common.NewBizError(404, "无生效协议")
	}
	return &ag, nil
}

func (s *Service) SaveAgreement(ctx context.Context, ag *model.OpsMerchantAgreement) error {
	if ag.Status == "" {
		ag.Status = "DRAFT"
	}
	if ag.ID == 0 {
		return s.db.WithContext(ctx).Create(ag).Error
	}
	return s.db.WithContext(ctx).Save(ag).Error
}

func (s *Service) SaveAgreementTerms(ctx context.Context, agreementID uint, terms []model.OpsMerchantAgreementTerm) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("agreement_id = ?", agreementID).Delete(&model.OpsMerchantAgreementTerm{}).Error; err != nil {
			return err
		}
		for i := range terms {
			terms[i].ID = 0
			terms[i].AgreementID = agreementID
			if err := tx.Create(&terms[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) ActivateAgreement(ctx context.Context, id uint) (*model.OpsMerchantAgreement, error) {
	var ag model.OpsMerchantAgreement
	if err := s.db.WithContext(ctx).First(&ag, id).Error; err != nil {
		return nil, err
	}
	if ag.Status != "DRAFT" && ag.Status != "PENDING" {
		return nil, common.NewBizError(400, "仅草稿/待生效可激活")
	}
	now := time.Now()
	ag.Status = "ACTIVE"
	ag.SignedAt = &now
	if err := s.db.WithContext(ctx).Save(&ag).Error; err != nil {
		return nil, err
	}
	return &ag, nil
}

func (s *Service) ListContracts(ctx context.Context, bookID uint, contractType string) ([]model.OpsContract, error) {
	q := s.db.WithContext(ctx).Where("book_id = ?", bookID)
	if contractType != "" {
		q = q.Where("contract_type = ?", contractType)
	}
	var list []model.OpsContract
	return list, q.Order("id desc").Find(&list).Error
}

func (s *Service) GetContract(ctx context.Context, id uint) (*model.OpsContract, error) {
	var c model.OpsContract
	if err := s.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) SaveContract(ctx context.Context, c *model.OpsContract) error {
	if c.Status == "" {
		c.Status = "DRAFT"
	}
	if c.ID == 0 {
		return s.db.WithContext(ctx).Create(c).Error
	}
	return s.db.WithContext(ctx).Save(c).Error
}

func (s *Service) RenderContract(ctx context.Context, id uint, params map[string]string) (string, error) {
	c, err := s.GetContract(ctx, id)
	if err != nil {
		return "", err
	}
	defaults := map[string]string{}
	if c.Params != "" {
		_ = json.Unmarshal([]byte(c.Params), &defaults)
	}
	for k, v := range params {
		defaults[k] = v
	}
	return RenderTemplate(c.ContractContent, defaults), nil
}

func RenderTemplate(content string, vars map[string]string) string {
	return placeholderRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := placeholderRe.FindStringSubmatch(m)
		if len(sub) < 3 {
			return m
		}
		key := sub[1]
		def := strings.TrimSpace(sub[2])
		if v, ok := vars[key]; ok && v != "" {
			return v
		}
		return def
	})
}

func (s *Service) ActivateContract(ctx context.Context, id uint) (*model.OpsContract, error) {
	var c model.OpsContract
	if err := s.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	if c.Status != "DRAFT" {
		return nil, common.NewBizError(400, "仅草稿可激活")
	}
	now := time.Now()
	c.Status = "ACTIVE"
	c.SignedAt = &now
	if err := s.db.WithContext(ctx).Save(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
