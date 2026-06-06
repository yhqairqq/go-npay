package account

import (
	"context"
	"fmt"
	"time"

	"gowork/internal/common"
	"gowork/internal/dto"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func (s *Service) ListInternalAccounts(ctx context.Context, bookID uint) ([]model.AccInternalAccount, error) {
	var list []model.AccInternalAccount
	err := s.db.WithContext(ctx).Where("book_id = ?", bookID).Find(&list).Error
	return list, err
}

func (s *Service) GetInternalAccount(ctx context.Context, id uint) (*model.AccInternalAccount, error) {
	var acc model.AccInternalAccount
	if err := s.db.WithContext(ctx).First(&acc, id).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *Service) InternalTrans(ctx context.Context, accountID uint, req dto.AccountTransRequest) (*model.AccInternalAccountFlow, error) {
	var acc model.AccInternalAccount
	if err := s.db.WithContext(ctx).First(&acc, accountID).Error; err != nil {
		return nil, err
	}
	if acc.Status != common.AccountStatusActive {
		return nil, common.ErrAccountInactive
	}
	dir := req.Direction
	if dir != common.DirectionDebit && dir != common.DirectionCredit {
		return nil, common.ErrInvalidDirection
	}
	key := req.IdempotentKey
	if key == "" {
		key = fmt.Sprintf("INT_%d_%s", accountID, req.BizNo)
	}
	var existing model.AccInternalAccountFlow
	if err := s.db.WithContext(ctx).Where("idempotent_key = ?", key).First(&existing).Error; err == nil {
		return &existing, nil
	}

	var flow model.AccInternalAccountFlow
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&acc, accountID).Error; err != nil {
			return err
		}
		before := acc.Balance
		after := before
		if dir == common.DirectionDebit {
			if before.LessThan(req.Amount) {
				return common.ErrInsufficientBal
			}
			after = before.Sub(req.Amount)
		} else {
			after = before.Add(req.Amount)
		}
		acc.Balance = after
		if err := tx.Save(&acc).Error; err != nil {
			return err
		}
		now := time.Now()
		flow = model.AccInternalAccountFlow{
			InternalAccountID: acc.ID, AccountNo: acc.AccountNo, BookID: acc.BookID,
			SceneCode: req.SceneCode, BizNo: req.BizNo, IdempotentKey: key,
			Direction: dir, Amount: req.Amount, BalanceBefore: before, BalanceAfter: after,
			Summary: req.Summary, Status: "SUCCESS", TransTime: now, AccountingDate: now,
		}
		return tx.Create(&flow).Error
	})
	return &flow, err
}

func (s *Service) OpenInternalAccount(ctx context.Context, acc *model.AccInternalAccount) (*model.AccInternalAccount, error) {
	if acc.AccountNo == "" {
		acc.AccountNo = fmt.Sprintf("IA%d", time.Now().UnixMilli())
	}
	if acc.Status == "" {
		acc.Status = common.AccountStatusActive
	}
	if acc.Currency == "" {
		acc.Currency = "CNY"
	}
	acc.Balance = decimal.Zero
	return acc, s.db.WithContext(ctx).Create(acc).Error
}
