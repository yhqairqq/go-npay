package mq

import (
	"context"
	"encoding/json"
	"log"

	"gowork/internal/accounting"
	"gowork/internal/pay"
	"gowork/internal/profitsharing"
	"gowork/pkg/pool"

	"github.com/apache/rocketmq-client-go/v2/primitive"
)

const TagPostingFlush = "POSTING_FLUSH"

type NpayConsumer struct {
	workers *pool.WorkerPool
	pay     *pay.Service
	ps      *profitsharing.Service
	acct    *accounting.Service
}

func NewNpayConsumer(workers *pool.WorkerPool, paySvc *pay.Service, psSvc *profitsharing.Service, acctSvc *accounting.Service) *NpayConsumer {
	return &NpayConsumer{workers: workers, pay: paySvc, ps: psSvc, acct: acctSvc}
}

func (c *NpayConsumer) Handle(ctx context.Context, msg *primitive.MessageExt) error {
	tag := msg.GetTags()
	body := msg.Body
	if c.workers != nil {
		c.workers.CtxGo(ctx, func() {
			if err := c.dispatch(ctx, tag, body); err != nil {
				log.Printf("[mq] handle tag=%s err=%v", tag, err)
			}
		})
		return nil
	}
	return c.dispatch(ctx, tag, body)
}

func (c *NpayConsumer) dispatch(ctx context.Context, tag string, body []byte) error {
	switch tag {
	case profitsharing.TagSplitExecute:
		var m struct {
			PayOrderNo string `json:"payOrderNo"`
		}
		if err := json.Unmarshal(body, &m); err != nil {
			return err
		}
		order, err := c.pay.Get(ctx, m.PayOrderNo)
		if err != nil {
			return err
		}
		_, err = c.ps.ExecuteForPayOrder(ctx, order)
		return err
	case TagPostingFlush:
		var m struct {
			BookID uint `json:"bookId"`
			Limit  int  `json:"limit"`
		}
		if err := json.Unmarshal(body, &m); err != nil {
			return err
		}
		_, err := c.acct.FlushBuffer(ctx, m.BookID, m.Limit)
		return err
	default:
		log.Printf("[mq] topic message tag=%s body=%s", tag, string(body))
		return nil
	}
}
