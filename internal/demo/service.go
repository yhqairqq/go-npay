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

type TransferRequest struct {
	FromAccountNo string          `json:"fromAccountNo" binding:"required"`
	ToAccountNo   string          `json:"toAccountNo" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	BizNo         string          `json:"bizNo" binding:"required"`
}

type TransferResult struct {
	BizNo   string `json:"bizNo"`
	Mode    string `json:"mode"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type Service struct {
	db  *gorm.DB
	xts *Coordinator
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// SeataTransfer simulates Seata AT mode with a local DB transaction.
func (s *Service) SeataTransfer(ctx context.Context, req TransferRequest) (*TransferResult, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var from, to model.DemoAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_no = ?", req.FromAccountNo).First(&from).Error; err != nil {
			return common.NewBizError(404, "付款账户不存在")
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_no = ?", req.ToAccountNo).First(&to).Error; err != nil {
			return common.NewBizError(404, "收款账户不存在")
		}
		if from.Balance.LessThan(req.Amount) {
			return common.NewBizError(400, "余额不足")
		}
		from.Balance = from.Balance.Sub(req.Amount)
		to.Balance = to.Balance.Add(req.Amount)
		from.Version++
		to.Version++
		if err := tx.Save(&from).Error; err != nil {
			return err
		}
		return tx.Save(&to).Error
	})
	if err != nil {
		return nil, err
	}
	return &TransferResult{BizNo: req.BizNo, Mode: "SEATA_AT", Status: "COMMITTED"}, nil
}

// XTSTry initiates TCC: freeze payer funds and record TRYING state.
func (s *Service) XTSTry(ctx context.Context, req TransferRequest) (*TransferResult, error) {
	body, _ := json.Marshal(req)
	txNo := "XTS_" + req.BizNo
	var existing model.DemoMqLocalTx
	if err := s.db.WithContext(ctx).Where("tx_no = ?", txNo).First(&existing).Error; err == nil {
		return &TransferResult{BizNo: req.BizNo, Mode: "XTS_TCC", Status: existing.State}, nil
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var from model.DemoAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_no = ?", req.FromAccountNo).First(&from).Error; err != nil {
			return common.NewBizError(404, "付款账户不存在")
		}
		if from.Balance.LessThan(req.Amount) {
			return common.NewBizError(400, "余额不足")
		}
		from.Balance = from.Balance.Sub(req.Amount)
		from.FrozenBalance = from.FrozenBalance.Add(req.Amount)
		from.Version++
		if err := tx.Save(&from).Error; err != nil {
			return err
		}
		return tx.Create(&model.DemoMqLocalTx{
			TxNo: txNo, State: "TRYING", MessageBody: string(body),
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return &TransferResult{BizNo: req.BizNo, Mode: "XTS_TCC", Status: "TRYING"}, nil
}

// XTSConfirm completes TCC: debit frozen, credit payee.
func (s *Service) XTSConfirm(ctx context.Context, bizNo string) (*TransferResult, error) {
	txNo := "XTS_" + bizNo
	var txRec model.DemoMqLocalTx
	if err := s.db.WithContext(ctx).Where("tx_no = ?", txNo).First(&txRec).Error; err != nil {
		return nil, common.NewBizError(404, "事务不存在")
	}
	if txRec.State == "COMMITTED" {
		return &TransferResult{BizNo: bizNo, Mode: "XTS_TCC", Status: "COMMITTED"}, nil
	}
	if txRec.State != "TRYING" {
		return nil, common.NewBizError(400, fmt.Sprintf("状态不可确认: %s", txRec.State))
	}
	var req TransferRequest
	if err := json.Unmarshal([]byte(txRec.MessageBody), &req); err != nil {
		return nil, err
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var from, to model.DemoAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_no = ?", req.FromAccountNo).First(&from).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_no = ?", req.ToAccountNo).First(&to).Error; err != nil {
			return err
		}
		if from.FrozenBalance.LessThan(req.Amount) {
			return common.NewBizError(400, "冻结余额不足")
		}
		from.FrozenBalance = from.FrozenBalance.Sub(req.Amount)
		to.Balance = to.Balance.Add(req.Amount)
		from.Version++
		to.Version++
		if err := tx.Save(&from).Error; err != nil {
			return err
		}
		if err := tx.Save(&to).Error; err != nil {
			return err
		}
		txRec.State = "COMMITTED"
		return tx.Save(&txRec).Error
	})
	if err != nil {
		return nil, err
	}
	return &TransferResult{BizNo: bizNo, Mode: "XTS_TCC", Status: "COMMITTED"}, nil
}

// XTSCancel rolls back TCC: unfreeze payer funds.
func (s *Service) XTSCancel(ctx context.Context, bizNo string) (*TransferResult, error) {
	txNo := "XTS_" + bizNo
	var txRec model.DemoMqLocalTx
	if err := s.db.WithContext(ctx).Where("tx_no = ?", txNo).First(&txRec).Error; err != nil {
		return nil, common.NewBizError(404, "事务不存在")
	}
	if txRec.State == "ROLLBACK" {
		return &TransferResult{BizNo: bizNo, Mode: "XTS_TCC", Status: "ROLLBACK"}, nil
	}
	if txRec.State != "TRYING" {
		return nil, common.NewBizError(400, fmt.Sprintf("状态不可取消: %s", txRec.State))
	}
	var req TransferRequest
	if err := json.Unmarshal([]byte(txRec.MessageBody), &req); err != nil {
		return nil, err
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var from model.DemoAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_no = ?", req.FromAccountNo).First(&from).Error; err != nil {
			return err
		}
		from.FrozenBalance = from.FrozenBalance.Sub(req.Amount)
		from.Balance = from.Balance.Add(req.Amount)
		from.Version++
		if err := tx.Save(&from).Error; err != nil {
			return err
		}
		txRec.State = "ROLLBACK"
		return tx.Save(&txRec).Error
	})
	if err != nil {
		return nil, err
	}
	return &TransferResult{BizNo: bizNo, Mode: "XTS_TCC", Status: "ROLLBACK"}, nil
}

// XTSTransfer runs full TCC flow: try → confirm.
func (s *Service) XTSTransfer(ctx context.Context, req TransferRequest) (*TransferResult, error) {
	if _, err := s.XTSTry(ctx, req); err != nil {
		return nil, err
	}
	return s.XTSConfirm(ctx, req.BizNo)
}

func (s *Service) ListDemoAccounts(ctx context.Context) ([]model.DemoAccount, error) {
	var list []model.DemoAccount
	return list, s.db.WithContext(ctx).Find(&list).Error
}
