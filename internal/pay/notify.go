package pay

import (
	"context"
	"strings"

	"gowork/internal/dto"
	"gowork/internal/model"

	"gorm.io/gorm"
)

type ChannelNotifyService struct {
	db  *gorm.DB
	pay *Service
}

func NewChannelNotifyService(db *gorm.DB, paySvc *Service) *ChannelNotifyService {
	return &ChannelNotifyService{db: db, pay: paySvc}
}

func (s *ChannelNotifyService) HandleNotify(ctx context.Context, channelCode string, payload dto.ChannelNotifyPayload) error {
	var existing model.ChnNotifyRecord
	if err := s.db.WithContext(ctx).Where("channel_code = ? AND notify_id = ?", channelCode, payload.NotifyID).First(&existing).Error; err == nil {
		return nil
	}
	s.db.WithContext(ctx).Create(&model.ChnNotifyRecord{
		ChannelCode: channelCode, NotifyID: payload.NotifyID,
		PayOrderNo: payload.PayOrderNo, Status: "PROCESSED",
	})
	if strings.EqualFold(payload.Status, "SUCCESS") {
		_, err := s.pay.OnPaySuccess(ctx, payload.PayOrderNo, payload.ChannelTradeNo)
		return err
	}
	return nil
}
