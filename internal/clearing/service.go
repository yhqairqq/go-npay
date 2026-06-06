package clearing

import (
	"context"
	"fmt"
	"time"

	"gowork/internal/account"
	"gowork/internal/dto"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Service struct {
	db      *gorm.DB
	account *account.Service
}

func NewService(db *gorm.DB, accountSvc *account.Service) *Service {
	return &Service{db: db, account: accountSvc}
}

func (s *Service) CreateBatch(ctx context.Context, bookID uint, clearingDate time.Time) (*model.ClrClearingBatch, error) {
	batch := model.ClrClearingBatch{
		BatchNo:      fmt.Sprintf("CLR%d", time.Now().UnixMilli()),
		BookID:       bookID,
		ClearingDate: clearingDate,
		TotalCount:   0,
		TotalAmount:  decimal.Zero,
		Status:       "PENDING",
	}
	if err := s.db.WithContext(ctx).Create(&batch).Error; err != nil {
		return nil, err
	}
	return &batch, nil
}

func (s *Service) Settle(ctx context.Context, req dto.SettlementRequest) (*model.ClrSettlementOrder, error) {
	sceneCode := req.SceneCode
	if sceneCode == "" {
		sceneCode = "SETTLEMENT_TRANSFER"
	}
	settlement := model.ClrSettlementOrder{
		SettlementNo:   fmt.Sprintf("STL%s", time.Now().Format("20060102150405")),
		BatchID:        req.BatchID,
		PayerAccountID: req.PayerAccountID,
		PayeeAccountID: req.PayeeAccountID,
		Amount:         req.Amount,
		Currency:       "CNY",
		Status:         "PROCESSING",
	}
	if err := s.db.WithContext(ctx).Create(&settlement).Error; err != nil {
		return nil, err
	}
	if err := s.account.Transfer(ctx, dto.AccountTransferRequest{
		PayerAccountID: req.PayerAccountID, PayeeAccountID: req.PayeeAccountID,
		SceneCode: sceneCode, BizNo: settlement.SettlementNo, IdempotentKey: settlement.SettlementNo,
		Amount: req.Amount, Summary: "结算划转",
	}); err != nil {
		return nil, err
	}
	now := time.Now()
	settlement.Status = "SETTLED"
	settlement.SettledAt = &now
	s.db.WithContext(ctx).Save(&settlement)
	return &settlement, nil
}

func (s *Service) ListSettlements(ctx context.Context, batchID uint) ([]model.ClrSettlementOrder, error) {
	var list []model.ClrSettlementOrder
	err := s.db.WithContext(ctx).Where("batch_id = ?", batchID).Find(&list).Error
	return list, err
}
