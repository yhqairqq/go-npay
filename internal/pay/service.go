package pay

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gowork/internal/account"
	"gowork/internal/common"
	"gowork/internal/dto"
	"gowork/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db        *gorm.DB
	account   *account.Service
	channel   *ChannelRouter
	splitHook SplitHook
}

func NewService(db *gorm.DB, accountSvc *account.Service, router *ChannelRouter) *Service {
	return &Service{db: db, account: accountSvc, channel: router}
}

func (s *Service) SetSplitHook(hook SplitHook) {
	s.splitHook = hook
}

func (s *Service) CreateAndPay(ctx context.Context, req dto.PayCreateRequest, merchantChannelID *uint, tradeOrderNo string) (*model.PayOrder, error) {
	if req.PayerAccountID == 0 || req.PayeeAccountID == 0 {
		return nil, common.NewBizError(400, "payerAccountId 和 payeeAccountId 必填")
	}
	if req.PayerAccountID == req.PayeeAccountID {
		return nil, common.NewBizError(400, "收付款账户不能相同")
	}
	if req.SceneCode == "" {
		req.SceneCode = "BALANCE_PAY"
	}
	if req.ChannelCode == "" {
		req.ChannelCode = common.ChannelBalance
	}
	if req.Currency == "" {
		req.Currency = "CNY"
	}

	var existing model.PayOrder
	if req.IdempotentKey != "" {
		if err := s.db.WithContext(ctx).Where("merchant_id = ? AND idempotent_key = ?", req.MerchantID, req.IdempotentKey).First(&existing).Error; err == nil {
			return &existing, nil
		}
	}
	if tradeOrderNo == "" {
		if err := s.db.WithContext(ctx).Where("merchant_id = ? AND merchant_order_no = ?", req.MerchantID, req.MerchantOrderNo).First(&existing).Error; err == nil {
			return &existing, nil
		}
	}

	fundSource := common.FundSourceExternal
	if strings.EqualFold(req.ChannelCode, common.ChannelBalance) {
		fundSource = common.FundSourceBalance
	}

	expired := time.Now().Add(30 * time.Minute)
	order := model.PayOrder{
		PayOrderNo:      fmt.Sprintf("P%d%s", time.Now().UnixMilli(), uuid.New().String()[:4]),
		MerchantID:      req.MerchantID,
		MerchantOrderNo: req.MerchantOrderNo,
		TradeOrderNo:    tradeOrderNo,
		BookID:          req.BookID,
		PayerAccountID:  req.PayerAccountID,
		PayeeAccountID:  req.PayeeAccountID,
		SceneCode:       req.SceneCode,
		ChannelCode:     req.ChannelCode,
		FundSource:      fundSource,
		MerchantChannelID: merchantChannelID,
		Amount:          req.Amount,
		Currency:        req.Currency,
		Subject:         req.Subject,
		PayMode:         req.PayMode,
		ClientType:      req.ClientType,
		Status:          common.PayStatusInit,
		IdempotentKey:   req.IdempotentKey,
		ExpiredAt:       &expired,
	}
	if err := s.db.WithContext(ctx).Create(&order).Error; err != nil {
		return nil, err
	}

	order.Status = common.PayStatusPaying
	if err := s.db.WithContext(ctx).Save(&order).Error; err != nil {
		return nil, err
	}

	result := s.channel.Pay(ctx, &order, req.AuthCode, req.OpenID, req.ClientIP)
	if result.ChannelTradeNo != "" {
		order.ChannelTradeNo = result.ChannelTradeNo
	}
	order.PayCredential = result.PayCredential
	if result.Accepted && result.SyncPaid {
		return s.OnPaySuccess(ctx, order.PayOrderNo, result.ChannelTradeNo)
	}
	if !result.Accepted {
		order.Status = common.PayStatusFailed
		order.ErrorCode = result.ErrorCode
		order.ErrorMsg = result.ErrorMsg
		s.db.WithContext(ctx).Save(&order)
	}
	return &order, nil
}

func (s *Service) OnPaySuccess(ctx context.Context, payOrderNo, channelTradeNo string) (*model.PayOrder, error) {
	var order model.PayOrder
	if err := s.db.WithContext(ctx).Where("pay_order_no = ?", payOrderNo).First(&order).Error; err != nil {
		return nil, err
	}
	if order.Status == common.PayStatusSuccess {
		return &order, nil
	}
	now := time.Now()
	order.ChannelTradeNo = channelTradeNo
	order.PaidAt = &now
	order.Status = common.PayStatusSuccess
	if err := s.db.WithContext(ctx).Save(&order).Error; err != nil {
		return nil, err
	}
	if err := s.settleFunds(ctx, &order); err != nil {
		return nil, err
	}
	if s.splitHook != nil {
		_ = s.splitHook.OnPaySuccess(ctx, &order)
	}
	if order.TradeOrderNo != "" {
		s.db.WithContext(ctx).Model(&model.TradeOrder{}).Where("trade_order_no = ?", order.TradeOrderNo).Updates(map[string]any{
			"status": common.TradeStatusPaid, "pay_order_no": order.PayOrderNo, "paid_at": now,
		})
	}
	return &order, nil
}

func (s *Service) settleFunds(ctx context.Context, order *model.PayOrder) error {
	key := "PAY_" + order.PayOrderNo
	if order.FundSource == common.FundSourceBalance && order.PayerAccountID > 0 && order.PayeeAccountID > 0 {
		return s.account.Transfer(ctx, dto.AccountTransferRequest{
			PayerAccountID: order.PayerAccountID, PayeeAccountID: order.PayeeAccountID,
			SceneCode: order.SceneCode, BizNo: order.PayOrderNo, IdempotentKey: key,
			Amount: order.Amount, Summary: "支付结算", FundSource: order.FundSource, ChannelCode: order.ChannelCode,
		})
	}
	if order.PayeeAccountID > 0 {
		_, err := s.account.Trans(ctx, dto.AccountTransRequest{
			AccountID: order.PayeeAccountID, SceneCode: order.SceneCode, BizNo: order.PayOrderNo,
			IdempotentKey: key + "_CREDIT", Direction: common.DirectionCredit, Amount: order.Amount,
			Summary: "外部入金", FundSource: order.FundSource, ChannelCode: order.ChannelCode,
		})
		return err
	}
	return nil
}

func (s *Service) Get(ctx context.Context, payOrderNo string) (*model.PayOrder, error) {
	var order model.PayOrder
	if err := s.db.WithContext(ctx).Where("pay_order_no = ?", payOrderNo).First(&order).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *Service) ListByPayer(ctx context.Context, payerAccountID uint) ([]model.PayOrder, error) {
	var orders []model.PayOrder
	err := s.db.WithContext(ctx).Where("payer_account_id = ?", payerAccountID).Order("id desc").Find(&orders).Error
	return orders, err
}

type RefundService struct {
	db        *gorm.DB
	account   *account.Service
	pay       *Service
	splitHook SplitHook
}

func NewRefundService(db *gorm.DB, accountSvc *account.Service, paySvc *Service) *RefundService {
	return &RefundService{db: db, account: accountSvc, pay: paySvc}
}

func (s *RefundService) SetSplitHook(hook SplitHook) {
	s.splitHook = hook
}

func (s *RefundService) CreateRefund(ctx context.Context, req dto.RefundCreateRequest) (*model.RefundOrder, error) {
	payOrder, err := s.pay.Get(ctx, req.PayOrderNo)
	if err != nil {
		return nil, err
	}
	if payOrder.Status != common.PayStatusSuccess {
		return nil, common.NewBizError(400, "支付单未成功，不能退款")
	}
	if req.Amount.GreaterThan(payOrder.Amount) {
		return nil, common.NewBizError(400, "退款金额不能超过支付金额")
	}
	if payOrder.MerchantID != req.MerchantID {
		return nil, common.NewBizError(400, "商户不匹配")
	}

	var existing model.RefundOrder
	if err := s.db.WithContext(ctx).Where("merchant_id = ? AND merchant_refund_no = ?", req.MerchantID, req.MerchantRefundNo).First(&existing).Error; err == nil {
		return &existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	refund := model.RefundOrder{
		RefundOrderNo:    fmt.Sprintf("R%d", time.Now().UnixMilli()),
		PayOrderNo:       req.PayOrderNo,
		MerchantID:       req.MerchantID,
		MerchantRefundNo: req.MerchantRefundNo,
		Amount:           req.Amount,
		Reason:           req.Reason,
		Status:           "INIT",
		IdempotentKey:    req.IdempotentKey,
	}
	if err := s.db.WithContext(ctx).Create(&refund).Error; err != nil {
		return nil, err
	}

	if payOrder.FundSource == common.FundSourceBalance && payOrder.PayerAccountID > 0 && payOrder.PayeeAccountID > 0 {
		if err := s.account.Transfer(ctx, dto.AccountTransferRequest{
			PayerAccountID: payOrder.PayeeAccountID, PayeeAccountID: payOrder.PayerAccountID,
			SceneCode: "REFUND", BizNo: refund.RefundOrderNo, IdempotentKey: "REFUND_" + refund.RefundOrderNo,
			Amount: req.Amount, Summary: "退款", FundSource: payOrder.FundSource, ChannelCode: payOrder.ChannelCode,
		}); err != nil {
			return nil, err
		}
	}

	now := time.Now()
	refund.Status = "SUCCESS"
	refund.ChannelRefundNo = "RF_" + uuid.New().String()[:8]
	refund.RefundedAt = &now
	if err := s.db.WithContext(ctx).Save(&refund).Error; err != nil {
		return nil, err
	}
	if s.splitHook != nil {
		full := req.Amount.Equal(payOrder.Amount)
		_ = s.splitHook.OnRefund(ctx, payOrder.PayOrderNo, refund.RefundOrderNo, req.Amount, full)
	}
	return &refund, nil
}

func (s *RefundService) Get(ctx context.Context, refundOrderNo string) (*model.RefundOrder, error) {
	var refund model.RefundOrder
	if err := s.db.WithContext(ctx).Where("refund_order_no = ?", refundOrderNo).First(&refund).Error; err != nil {
		return nil, err
	}
	return &refund, nil
}

func (s *RefundService) ListByPayOrder(ctx context.Context, payOrderNo string) ([]model.RefundOrder, error) {
	var refunds []model.RefundOrder
	err := s.db.WithContext(ctx).Where("pay_order_no = ?", payOrderNo).Find(&refunds).Error
	return refunds, err
}
