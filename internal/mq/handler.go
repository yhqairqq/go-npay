package mq

import (
	"context"
	"log"

	"gowork/pkg/pool"

	"github.com/apache/rocketmq-client-go/v2/primitive"
)

type Handler struct {
	workers *pool.WorkerPool
}

func NewHandler(workers *pool.WorkerPool) *Handler {
	return &Handler{workers: workers}
}

func (h *Handler) Handle(ctx context.Context, msg *primitive.MessageExt) error {
	if h.workers == nil {
		logMessage(msg)
		return nil
	}

	h.workers.CtxGo(ctx, func() {
		logMessage(msg)
	})
	return nil
}

func logMessage(msg *primitive.MessageExt) {
	log.Printf("[rocketmq] topic=%s tag=%s msgId=%s body=%s",
		msg.Topic, msg.GetTags(), msg.MsgId, string(msg.Body))
}
