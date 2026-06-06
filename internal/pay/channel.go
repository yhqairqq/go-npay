package pay

import (
	"context"

	"gowork/internal/common"
	"gowork/internal/model"

	"gorm.io/gorm"
)

type PayResult struct {
	Accepted       bool
	SyncPaid       bool
	ChannelTradeNo string
	PayCredential  string
	ErrorCode      string
	ErrorMsg       string
}

type ChannelAdapter interface {
	Code() string
	Pay(ctx context.Context, order *model.PayOrder, authCode, openID, clientIP string) PayResult
}

type balanceAdapter struct{}

func (a *balanceAdapter) Code() string { return common.ChannelBalance }

func (a *balanceAdapter) Pay(ctx context.Context, order *model.PayOrder, authCode, openID, clientIP string) PayResult {
	return PayResult{Accepted: true, SyncPaid: true, ChannelTradeNo: "BAL_" + order.PayOrderNo}
}

type mockAdapter struct{}

func (a *mockAdapter) Code() string { return common.ChannelMock }

func (a *mockAdapter) Pay(ctx context.Context, order *model.PayOrder, authCode, openID, clientIP string) PayResult {
	return PayResult{Accepted: true, SyncPaid: false, PayCredential: `{"mockPayUrl":"https://mock.pay/"}`}
}

type ChannelRouter struct {
	adapters map[string]ChannelAdapter
}

func NewChannelRouter() *ChannelRouter {
	r := &ChannelRouter{adapters: map[string]ChannelAdapter{}}
	r.Register(&balanceAdapter{})
	r.Register(&mockAdapter{})
	return r
}

func (r *ChannelRouter) Register(a ChannelAdapter) {
	r.adapters[a.Code()] = a
}

func (r *ChannelRouter) Pay(ctx context.Context, order *model.PayOrder, authCode, openID, clientIP string) PayResult {
	a, ok := r.adapters[order.ChannelCode]
	if !ok {
		return PayResult{Accepted: false, ErrorCode: "CHANNEL_NOT_FOUND", ErrorMsg: "渠道未配置"}
	}
	return a.Pay(ctx, order, authCode, openID, clientIP)
}

func (r *ChannelRouter) ResolveMerchantChannel(ctx context.Context, db *gorm.DB, merchantID uint, channelCode string) (*model.ChnMerchantChannel, error) {
	var mc model.ChnMerchantChannel
	err := db.WithContext(ctx).Where("merchant_id = ? AND channel_code = ? AND status = 'ACTIVE'", merchantID, channelCode).First(&mc).Error
	if err != nil {
		return nil, err
	}
	return &mc, nil
}
