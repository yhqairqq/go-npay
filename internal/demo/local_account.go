package demo

import (
	"context"
	"encoding/json"
	"fmt"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Service) OpenLocalAccount(ctx context.Context, accountNo string, balance decimal.Decimal) (*model.DemoAccount, error) {
	acc := model.DemoAccount{AccountNo: accountNo, Balance: balance, Status: "ACTIVE", Version: 1}
	if err := s.db.WithContext(ctx).Create(&acc).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *Service) ChangeLocalBalance(ctx context.Context, accountNo, direction string, amount decimal.Decimal) (*model.DemoAccount, error) {
	var acc model.DemoAccount
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("account_no = ?", accountNo).First(&acc).Error; err != nil {
			return common.NewBizError(404, "账户不存在")
		}
		switch direction {
		case "DEBIT":
			if acc.Balance.LessThan(amount) {
				return common.NewBizError(400, "余额不足")
			}
			acc.Balance = acc.Balance.Sub(amount)
		case "CREDIT":
			acc.Balance = acc.Balance.Add(amount)
		default:
			return common.NewBizError(400, "direction 必须为 DEBIT 或 CREDIT")
		}
		acc.Version++
		return tx.Save(&acc).Error
	})
	return &acc, err
}

func (s *Service) SeataTransferRollbackDemo(ctx context.Context, req TransferRequest) (*TransferResult, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var from model.DemoAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("account_no = ?", req.FromAccountNo).First(&from).Error; err != nil {
			return err
		}
		from.Balance = from.Balance.Sub(req.Amount)
		if err := tx.Save(&from).Error; err != nil {
			return err
		}
		return fmt.Errorf("模拟 Seata 全局回滚")
	})
	if err != nil {
		return &TransferResult{BizNo: req.BizNo, Mode: "SEATA_AT", Status: "ROLLBACK", Message: err.Error()}, nil
	}
	return &TransferResult{BizNo: req.BizNo, Mode: "SEATA_AT", Status: "COMMITTED"}, nil
}

type MqSendRequest struct {
	Tag  string `json:"tag"`
	Body string `json:"body"`
}

func (s *Service) MqSend(ctx context.Context, pub MessagePublisher, req MqSendRequest) error {
	if pub == nil {
		return common.NewBizError(503, "MQ 未启用")
	}
	return pub.Send(ctx, req.Tag, []byte(req.Body))
}

type MessagePublisher interface {
	Send(ctx context.Context, tag string, body []byte) error
}

func (s *Service) SaveMqLocalTx(ctx context.Context, txNo, state, body string) error {
	var rec model.DemoMqLocalTx
	err := s.db.WithContext(ctx).Where("tx_no = ?", txNo).First(&rec).Error
	if err == nil {
		rec.State = state
		rec.MessageBody = body
		return s.db.WithContext(ctx).Save(&rec).Error
	}
	return s.db.WithContext(ctx).Create(&model.DemoMqLocalTx{TxNo: txNo, State: state, MessageBody: body}).Error
}

func (s *Service) GetMqLocalTx(ctx context.Context, txNo string) (*model.DemoMqLocalTx, error) {
	var rec model.DemoMqLocalTx
	if err := s.db.WithContext(ctx).Where("tx_no = ?", txNo).First(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func EncodeMqBody(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
