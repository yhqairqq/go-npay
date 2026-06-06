package ops

import (
	"context"

	"gowork/internal/model"
)

func (s *Service) SaveMerchant(ctx context.Context, m *model.OpsMerchant) error {
	if m.ID == 0 {
		return s.db.WithContext(ctx).Create(m).Error
	}
	return s.db.WithContext(ctx).Save(m).Error
}

func (s *Service) ListSceneCodes(ctx context.Context) ([]model.OpsSceneCode, error) {
	var list []model.OpsSceneCode
	err := s.db.WithContext(ctx).Where("status = 'ACTIVE'").Find(&list).Error
	return list, err
}

func (s *Service) ListAgreementTemplates(ctx context.Context, bookID uint, agreementType string) ([]model.OpsMerchantAgreement, error) {
	q := s.db.WithContext(ctx).Where("book_id = ? AND is_template = 'Y'", bookID)
	if agreementType != "" {
		q = q.Where("agreement_type = ?", agreementType)
	}
	var list []model.OpsMerchantAgreement
	return list, q.Find(&list).Error
}

func (s *Service) ListContractTemplates(ctx context.Context, bookID uint) ([]model.OpsContract, error) {
	var list []model.OpsContract
	err := s.db.WithContext(ctx).Where("book_id = ? AND contract_no LIKE 'TPL%'", bookID).Find(&list).Error
	return list, err
}
