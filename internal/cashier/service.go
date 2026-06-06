package cashier

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gowork/internal/common"
	"gowork/internal/dto"
	"gowork/internal/model"
	"gowork/internal/pay"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Service struct {
	db   *gorm.DB
	pay  *pay.Service
}

func NewService(db *gorm.DB, paySvc *pay.Service) *Service {
	return &Service{db: db, pay: paySvc}
}

type CheckoutVO struct {
	TradeOrderNo string `json:"tradeOrderNo"`
	SessionToken string `json:"sessionToken"`
	CashierURL   string `json:"cashierUrl"`
}

type QueryVO struct {
	TradeOrderNo string           `json:"tradeOrderNo"`
	PayOrderNo   string           `json:"payOrderNo"`
	TradeStatus  string           `json:"tradeStatus"`
	PayStatus    string           `json:"payStatus"`
	Amount       decimal.Decimal  `json:"amount"`
	PayOrder     *model.PayOrder  `json:"payOrder,omitempty"`
}

type SessionVO struct {
	model.CashierSession
	PaymentMethods []string `json:"paymentMethods"`
	TradeStatus    string   `json:"tradeStatus,omitempty"`
	PayStatus      string   `json:"payStatus,omitempty"`
}

func (s *Service) CreateTrade(ctx context.Context, req dto.TradeCreateRequest) (*model.TradeOrder, error) {
	if req.SceneCode == "" {
		req.SceneCode = "BALANCE_PAY"
	}
	if req.Currency == "" {
		req.Currency = "CNY"
	}
	var existing model.TradeOrder
	if err := s.db.WithContext(ctx).Where("merchant_id = ? AND merchant_order_no = ?", req.MerchantID, req.MerchantOrderNo).First(&existing).Error; err == nil {
		return &existing, nil
	}
	expired := time.Now().Add(30 * time.Minute)
	trade := model.TradeOrder{
		TradeOrderNo:    fmt.Sprintf("T%d%s", time.Now().UnixMilli(), uuid.New().String()[:4]),
		MerchantID:      req.MerchantID,
		MerchantOrderNo: req.MerchantOrderNo,
		BookID:          req.BookID,
		PayerAccountID:  req.PayerAccountID,
		PayeeAccountID:  req.PayeeAccountID,
		SceneCode:       req.SceneCode,
		Amount:          req.Amount,
		Currency:        req.Currency,
		Subject:         req.Subject,
		ClientType:      req.ClientType,
		Status:          common.TradeStatusWaitPay,
		ExpiredAt:       &expired,
	}
	if err := s.db.WithContext(ctx).Create(&trade).Error; err != nil {
		return nil, err
	}
	return &trade, nil
}

func (s *Service) Checkout(ctx context.Context, req dto.TradeCreateRequest) (*CheckoutVO, error) {
	trade, err := s.CreateTrade(ctx, req)
	if err != nil {
		return nil, err
	}
	session, err := s.openSession(ctx, trade.TradeOrderNo, req.ClientType)
	if err != nil {
		return nil, err
	}
	return &CheckoutVO{
		TradeOrderNo: trade.TradeOrderNo,
		SessionToken: session.SessionToken,
		CashierURL:   "/api/cashier/index.html?token=" + session.SessionToken,
	}, nil
}

func (s *Service) Micropay(ctx context.Context, req dto.CashierMicropayRequest) (*QueryVO, error) {
	req.ClientType = "POS"
	trade, err := s.CreateTrade(ctx, req.TradeCreateRequest)
	if err != nil {
		return nil, err
	}
	s.markPaying(ctx, trade.TradeOrderNo)
	channelCode := req.ChannelCode
	idempotentKey := req.IdempotentKey
	if idempotentKey == "" {
		idempotentKey = "MP_" + trade.TradeOrderNo
	}
	payReq := dto.PayCreateRequest{
		MerchantID: trade.MerchantID, MerchantOrderNo: trade.TradeOrderNo + "_" + channelCode,
		BookID: trade.BookID, PayerAccountID: trade.PayerAccountID, PayeeAccountID: trade.PayeeAccountID,
		SceneCode: trade.SceneCode, ChannelCode: channelCode, Amount: trade.Amount, Currency: trade.Currency,
		Subject: trade.Subject, PayMode: "MICROPAY", ClientType: req.ClientType,
		AuthCode: req.AuthCode, ClientIP: req.ClientIP, IdempotentKey: idempotentKey,
	}
	order, err := s.pay.CreateAndPay(ctx, payReq, nil, trade.TradeOrderNo)
	if err != nil {
		return nil, err
	}
	return s.buildQueryVO(trade, order)
}

func (s *Service) Pay(ctx context.Context, token string, req dto.CashierPayRequest) (*SessionVO, error) {
	session, err := s.getSession(ctx, token)
	if err != nil {
		return nil, err
	}
	trade, err := s.getTrade(ctx, session.TradeOrderNo)
	if err != nil {
		return nil, err
	}
	if err := s.assertPayable(trade); err != nil {
		return nil, err
	}
	channelCode := req.ChannelCode
	if channelCode == "" {
		channelCode = common.ChannelBalance
	}
	payMode := req.PayMode
	if payMode == "" {
		if channelCode == common.ChannelBalance {
			payMode = "BALANCE"
		} else {
			payMode = "NATIVE"
		}
	}
	s.markPaying(ctx, trade.TradeOrderNo)
	payReq := dto.PayCreateRequest{
		MerchantID: trade.MerchantID, MerchantOrderNo: trade.TradeOrderNo + "_" + channelCode,
		BookID: trade.BookID, PayerAccountID: trade.PayerAccountID, PayeeAccountID: trade.PayeeAccountID,
		SceneCode: trade.SceneCode, ChannelCode: channelCode, Amount: trade.Amount, Currency: trade.Currency,
		Subject: trade.Subject, PayMode: payMode, ClientType: session.ClientType,
		AuthCode: req.AuthCode, OpenID: req.OpenID, ClientIP: req.ClientIP,
		IdempotentKey: fmt.Sprintf("CS_%s_%s_%s", token, channelCode, payMode),
	}
	order, err := s.pay.CreateAndPay(ctx, payReq, nil, trade.TradeOrderNo)
	if err != nil {
		return nil, err
	}
	session.PayOrderNo = order.PayOrderNo
	if order.Status == common.PayStatusSuccess {
		session.Status = common.SessionStatusCompleted
	} else {
		session.Status = common.SessionStatusPaying
	}
	s.db.WithContext(ctx).Save(session)
	vo := &SessionVO{CashierSession: *session, PaymentMethods: []string{"BALANCE", "MOCK"}}
	return vo, nil
}

func (s *Service) QueryByTrade(ctx context.Context, tradeOrderNo string) (*QueryVO, error) {
	trade, err := s.getTrade(ctx, tradeOrderNo)
	if err != nil {
		return nil, err
	}
	var order *model.PayOrder
	if trade.PayOrderNo != "" {
		order, _ = s.pay.Get(ctx, trade.PayOrderNo)
	}
	return s.buildQueryVO(trade, order)
}

func (s *Service) QueryByPay(ctx context.Context, payOrderNo string) (*QueryVO, error) {
	order, err := s.pay.Get(ctx, payOrderNo)
	if err != nil {
		return nil, err
	}
	trade, _ := s.getTrade(ctx, order.TradeOrderNo)
	return s.buildQueryVO(trade, order)
}

func (s *Service) CloseTrade(ctx context.Context, tradeOrderNo string) (*QueryVO, error) {
	trade, err := s.getTrade(ctx, tradeOrderNo)
	if err != nil {
		return nil, err
	}
	trade.Status = common.TradeStatusClosed
	s.db.WithContext(ctx).Save(trade)
	return s.buildQueryVO(trade, nil)
}

func (s *Service) GetSession(ctx context.Context, token string) (*SessionVO, error) {
	session, err := s.getSession(ctx, token)
	if err != nil {
		return nil, err
	}
	return &SessionVO{CashierSession: *session, PaymentMethods: []string{"BALANCE", "MOCK"}}, nil
}

func (s *Service) PollResult(ctx context.Context, token string) (*SessionVO, error) {
	session, err := s.getSession(ctx, token)
	if err != nil {
		return nil, err
	}
	trade, err := s.getTrade(ctx, session.TradeOrderNo)
	if err != nil {
		return nil, err
	}
	if trade.PayOrderNo != "" {
		order, err := s.pay.Get(ctx, trade.PayOrderNo)
		if err == nil {
			session.PayOrderNo = order.PayOrderNo
			switch order.Status {
			case common.PayStatusSuccess:
				session.Status = common.SessionStatusCompleted
				trade.Status = common.TradeStatusPaid
				s.db.WithContext(ctx).Save(trade)
			case common.PayStatusFailed:
				session.Status = common.SessionStatusOpen
			default:
				session.Status = common.SessionStatusPaying
			}
			s.db.WithContext(ctx).Save(session)
		}
	}
	vo := &SessionVO{CashierSession: *session, PaymentMethods: []string{"BALANCE", "MOCK"}}
	if trade.PayOrderNo != "" {
		if order, err := s.pay.Get(ctx, trade.PayOrderNo); err == nil {
			vo.PayStatus = order.Status
		}
	}
	vo.TradeStatus = trade.Status
	return vo, nil
}

func (s *Service) OpenSession(ctx context.Context, req dto.TradeCreateRequest) (*model.CashierSession, error) {
	trade, err := s.CreateTrade(ctx, req)
	if err != nil {
		return nil, err
	}
	return s.openSession(ctx, trade.TradeOrderNo, req.ClientType)
}

func (s *Service) openSession(ctx context.Context, tradeOrderNo, clientType string) (*model.CashierSession, error) {
	var existing model.CashierSession
	if err := s.db.WithContext(ctx).Where("trade_order_no = ? AND status = ?", tradeOrderNo, common.SessionStatusOpen).First(&existing).Error; err == nil {
		if existing.ExpiredAt.After(time.Now()) {
			return &existing, nil
		}
	}
	session := model.CashierSession{
		SessionToken: strings.ReplaceAll(uuid.New().String(), "-", ""),
		TradeOrderNo: tradeOrderNo,
		ClientType:   clientType,
		Status:       common.SessionStatusOpen,
		ExpiredAt:    time.Now().Add(15 * time.Minute),
	}
	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (s *Service) getSession(ctx context.Context, token string) (*model.CashierSession, error) {
	var session model.CashierSession
	if err := s.db.WithContext(ctx).Where("session_token = ?", token).First(&session).Error; err != nil {
		return nil, err
	}
	if session.ExpiredAt.Before(time.Now()) {
		session.Status = common.SessionStatusExpired
		s.db.WithContext(ctx).Save(&session)
		return nil, common.NewBizError(400, "收银台会话已过期")
	}
	return &session, nil
}

func (s *Service) getTrade(ctx context.Context, tradeOrderNo string) (*model.TradeOrder, error) {
	var trade model.TradeOrder
	if err := s.db.WithContext(ctx).Where("trade_order_no = ?", tradeOrderNo).First(&trade).Error; err != nil {
		return nil, err
	}
	return &trade, nil
}

func (s *Service) assertPayable(trade *model.TradeOrder) error {
	if trade.Status == common.TradeStatusPaid {
		return common.NewBizError(400, "交易已支付")
	}
	if trade.Status == common.TradeStatusClosed {
		return common.NewBizError(400, "交易已关闭")
	}
	return nil
}

func (s *Service) markPaying(ctx context.Context, tradeOrderNo string) {
	s.db.WithContext(ctx).Model(&model.TradeOrder{}).Where("trade_order_no = ?", tradeOrderNo).Update("status", common.TradeStatusPaying)
}

func (s *Service) buildQueryVO(trade *model.TradeOrder, order *model.PayOrder) (*QueryVO, error) {
	vo := &QueryVO{Amount: trade.Amount}
	if trade != nil {
		vo.TradeOrderNo = trade.TradeOrderNo
		vo.TradeStatus = trade.Status
	}
	if order != nil {
		vo.PayOrderNo = order.PayOrderNo
		vo.PayStatus = order.Status
		vo.PayOrder = order
	}
	return vo, nil
}
