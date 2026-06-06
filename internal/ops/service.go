package ops

import (
	"context"

	"gowork/internal/model"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListMerchants(ctx context.Context) ([]model.OpsMerchant, error) {
	var list []model.OpsMerchant
	err := s.db.WithContext(ctx).Find(&list).Error
	return list, err
}

func (s *Service) GetMerchant(ctx context.Context, id uint) (*model.OpsMerchant, error) {
	var m model.OpsMerchant
	if err := s.db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}
