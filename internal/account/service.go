package account

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gowork/internal/common"
	"gowork/internal/dto"
	"gowork/internal/event"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Service struct {
	db  *gorm.DB
	bus event.Publisher
}

func NewService(db *gorm.DB, bus event.Publisher) *Service {
	return &Service{db: db, bus: bus}
}

func (s *Service) OpenCustomer(ctx context.Context, acc *model.AccCustomerAccount) (*model.AccCustomerAccount, error) {
	if acc.AccountNo == "" {
		acc.AccountNo = fmt.Sprintf("CA%d", time.Now().UnixMilli())
	}
	if acc.Status == "" {
		acc.Status = common.AccountStatusActive
	}
	if acc.Currency == "" {
		acc.Currency = "CNY"
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(acc).Error; err != nil {
			return err
		}
		return tx.Create(&model.AccCustomerBalance{
			CustomerAccountID: acc.ID,
			AvailableBalance:  decimal.Zero,
			FrozenBalance:     decimal.Zero,
		}).Error
	})
	return acc, err
}

func (s *Service) GetCustomer(ctx context.Context, id uint) (*model.AccCustomerAccount, error) {
	var acc model.AccCustomerAccount
	if err := s.db.WithContext(ctx).First(&acc, id).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *Service) GetBalance(ctx context.Context, id uint) (*model.AccCustomerBalance, error) {
	var bal model.AccCustomerBalance
	if err := s.db.WithContext(ctx).Where("customer_account_id = ?", id).First(&bal).Error; err != nil {
		return nil, err
	}
	return &bal, nil
}

func (s *Service) Trans(ctx context.Context, req dto.AccountTransRequest) (*model.AccCustomerAccountFlow, error) {
	var flow model.AccCustomerAccountFlow
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.IdempotentKey != "" {
			if err := tx.Where("customer_account_id = ? AND idempotent_key = ?", req.AccountID, req.IdempotentKey).First(&flow).Error; err == nil {
				return nil
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}

		var acc model.AccCustomerAccount
		if err := tx.First(&acc, req.AccountID).Error; err != nil {
			return err
		}
		if acc.Status != common.AccountStatusActive {
			return common.ErrAccountInactive
		}

		dir := strings.ToUpper(req.Direction)
		delta, err := calcAvailDelta(dir, req.Amount)
		if err != nil {
			return err
		}

		var bal model.AccCustomerBalance
		if err := tx.Where("customer_account_id = ?", req.AccountID).First(&bal).Error; err != nil {
			return err
		}
		if bal.AvailableBalance.Add(delta).LessThan(decimal.Zero) {
			return common.ErrInsufficientBal
		}

		availBefore := bal.AvailableBalance
		availAfter := availBefore.Add(delta)
		if err := tx.Model(&bal).Update("available_balance", availAfter).Error; err != nil {
			return err
		}

		now := time.Now()
		fundSource := req.FundSource
		if fundSource == "" {
			fundSource = common.FundSourceBalance
		}
		flow = model.AccCustomerAccountFlow{
			CustomerAccountID: req.AccountID,
			AccountNo:         acc.AccountNo,
			BookID:            acc.BookID,
			AccountingDate:    now,
			FlowType:          "NORMAL",
			SceneCode:         req.SceneCode,
			BizNo:             req.BizNo,
			IdempotentKey:     req.IdempotentKey,
			Direction:         dir,
			Amount:            req.Amount,
			AvailBefore:       availBefore,
			AvailAfter:        availAfter,
			FrozenBefore:      bal.FrozenBalance,
			FrozenAfter:       bal.FrozenBalance,
			Currency:          acc.Currency,
			Summary:           req.Summary,
			Status:            "SUCCESS",
			TransTime:         now,
		}
		if err := tx.Create(&flow).Error; err != nil {
			return err
		}

		evt := buildEvent(&acc, &flow, req.PayerAccountID, req.PayeeAccountID, fundSource, req.ChannelCode)
		go s.bus.Publish(evt)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &flow, nil
}

func (s *Service) Transfer(ctx context.Context, req dto.AccountTransferRequest) error {
	baseKey := req.IdempotentKey
	if baseKey == "" {
		baseKey = req.BizNo
	}
	summary := req.Summary
	debitSummary := summary + " 出款"
	creditSummary := summary + " 入款"
	if summary == "" {
		debitSummary = "支付出款"
		creditSummary = "支付入款"
	}

	payerID := req.PayerAccountID
	payeeID := req.PayeeAccountID
	_, err := s.Trans(ctx, dto.AccountTransRequest{
		AccountID: req.PayerAccountID, SceneCode: req.SceneCode, BizNo: req.BizNo,
		IdempotentKey: baseKey + "_DEBIT", Direction: common.DirectionDebit,
		Amount: req.Amount, Summary: debitSummary, FundSource: req.FundSource,
		ChannelCode: req.ChannelCode, PayerAccountID: &payerID, PayeeAccountID: &payeeID,
	})
	if err != nil {
		return err
	}
	_, err = s.Trans(ctx, dto.AccountTransRequest{
		AccountID: req.PayeeAccountID, SceneCode: req.SceneCode, BizNo: req.BizNo,
		IdempotentKey: baseKey + "_CREDIT", Direction: common.DirectionCredit,
		Amount: req.Amount, Summary: creditSummary, FundSource: req.FundSource,
		ChannelCode: req.ChannelCode, PayerAccountID: &payerID, PayeeAccountID: &payeeID,
	})
	return err
}

func (s *Service) ListFlows(ctx context.Context, accountID uint) ([]model.AccCustomerAccountFlow, error) {
	var flows []model.AccCustomerAccountFlow
	err := s.db.WithContext(ctx).Where("customer_account_id = ?", accountID).Order("id desc").Find(&flows).Error
	return flows, err
}

func (s *Service) Freeze(ctx context.Context, req dto.AccountFreezeRequest) (*model.AccAccountFreeze, error) {
	var freeze model.AccAccountFreeze
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var bal model.AccCustomerBalance
		if err := tx.Where("customer_account_id = ?", req.CustomerAccountID).First(&bal).Error; err != nil {
			return err
		}
		if bal.AvailableBalance.LessThan(req.Amount) {
			return common.ErrInsufficientBal
		}
		availAfter := bal.AvailableBalance.Sub(req.Amount)
		frozenAfter := bal.FrozenBalance.Add(req.Amount)
		if err := tx.Model(&bal).Updates(map[string]any{
			"available_balance": availAfter,
			"frozen_balance":    frozenAfter,
		}).Error; err != nil {
			return err
		}
		freeze = model.AccAccountFreeze{
			FreezeNo:          fmt.Sprintf("FZ%d", time.Now().UnixMilli()),
			CustomerAccountID: req.CustomerAccountID,
			Amount:            req.Amount,
			RemainAmount:      req.Amount,
			FreezeType:        req.FreezeType,
			FreezeReason:      req.FreezeReason,
			BizNo:             req.BizNo,
			Status:            "FROZEN",
		}
		return tx.Create(&freeze).Error
	})
	return &freeze, err
}

func (s *Service) Unfreeze(ctx context.Context, req dto.AccountUnfreezeRequest) (*model.AccAccountFreeze, error) {
	var freeze model.AccAccountFreeze
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("freeze_no = ?", req.FreezeNo).First(&freeze).Error; err != nil {
			return err
		}
		if freeze.RemainAmount.LessThan(req.Amount) {
			return common.NewBizError(400, "解冻金额超过剩余冻结金额")
		}
		var bal model.AccCustomerBalance
		if err := tx.Where("customer_account_id = ?", freeze.CustomerAccountID).First(&bal).Error; err != nil {
			return err
		}
		if err := tx.Model(&bal).Updates(map[string]any{
			"available_balance": bal.AvailableBalance.Add(req.Amount),
			"frozen_balance":    bal.FrozenBalance.Sub(req.Amount),
		}).Error; err != nil {
			return err
		}
		freeze.RemainAmount = freeze.RemainAmount.Sub(req.Amount)
		if freeze.RemainAmount.IsZero() {
			freeze.Status = "RELEASED"
			now := time.Now()
			freeze.ReleasedAt = &now
		} else {
			freeze.Status = "PARTIAL"
		}
		return tx.Save(&freeze).Error
	})
	return &freeze, err
}

func calcAvailDelta(direction string, amount decimal.Decimal) (decimal.Decimal, error) {
	switch strings.ToUpper(direction) {
	case common.DirectionDebit:
		return amount.Neg(), nil
	case common.DirectionCredit:
		return amount, nil
	default:
		return decimal.Zero, common.ErrInvalidDirection
	}
}

func buildEvent(acc *model.AccCustomerAccount, flow *model.AccCustomerAccountFlow, payerID, payeeID *uint, fundSource, channelCode string) common.AccountTransactionEvent {
	evt := common.AccountTransactionEvent{
		FlowID: flow.ID, AccountID: acc.ID, AccountNo: acc.AccountNo, BookID: acc.BookID,
		SceneCode: flow.SceneCode, BizNo: flow.BizNo, IdempotentKey: flow.IdempotentKey,
		Direction: flow.Direction, Amount: flow.Amount, Currency: flow.Currency,
		Summary: flow.Summary, TransTime: flow.TransTime, AccountingDate: flow.AccountingDate,
		AvailBefore: flow.AvailBefore, AvailAfter: flow.AvailAfter,
		FrozenBefore: flow.FrozenBefore, FrozenAfter: flow.FrozenAfter,
		AccountType: acc.CustomerType, ChannelCode: channelCode, FundSource: fundSource,
		EventCode: "PAY_SUCCESS", PayerAccountID: payerID, PayeeAccountID: payeeID,
	}
	if evt.PayerAccountID == nil && flow.Direction == common.DirectionDebit {
		id := acc.ID
		evt.PayerAccountID = &id
	}
	if evt.PayeeAccountID == nil && flow.Direction == common.DirectionCredit {
		id := acc.ID
		evt.PayeeAccountID = &id
	}
	return evt
}
