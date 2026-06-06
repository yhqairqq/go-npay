package mq

import (
	"context"
	"fmt"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
)

type Producer struct {
	p     rocketmq.Producer
	topic string
}

func NewProducer(nameServer, group, topic string) (*Producer, error) {
	p, err := rocketmq.NewProducer(
		producer.WithNameServer([]string{nameServer}),
		producer.WithGroupName(group),
		producer.WithRetry(2),
	)
	if err != nil {
		return nil, fmt.Errorf("new producer: %w", err)
	}
	if err := p.Start(); err != nil {
		return nil, fmt.Errorf("start producer: %w", err)
	}
	return &Producer{p: p, topic: topic}, nil
}

func (p *Producer) Send(ctx context.Context, tag string, body []byte) error {
	_, err := p.SendWithResult(ctx, tag, body)
	return err
}

func (p *Producer) SendWithResult(ctx context.Context, tag string, body []byte) (*primitive.SendResult, error) {
	msg := primitive.NewMessage(p.topic, body)
	if tag != "" {
		msg.WithTag(tag)
	}
	return p.p.SendSync(ctx, msg)
}

func (p *Producer) Close() error {
	return p.p.Shutdown()
}
