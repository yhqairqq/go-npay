package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"gowork/internal/config"
	"gowork/pkg/mq"
)

func main() {
	cfg := config.Load()

	log.Printf("connecting nameserver=%s topic=%s group=%s",
		cfg.RocketMQNameServer, cfg.RocketMQTopic, cfg.RocketMQProducerGroup)

	producer, err := mq.NewProducer(cfg.RocketMQNameServer, cfg.RocketMQProducerGroup, cfg.RocketMQTopic)
	if err != nil {
		log.Fatalf("connect rocketmq: %v", err)
	}
	defer producer.Close()

	body := fmt.Sprintf(`{"event":"test","message":"hello rocketmq","time":"%s"}`, time.Now().Format(time.RFC3339))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := producer.SendWithResult(ctx, "test", []byte(body))
	if err != nil {
		log.Fatalf("send failed: %v", err)
	}

	fmt.Println("send success")
	fmt.Printf("  topic     : %s\n", cfg.RocketMQTopic)
	fmt.Printf("  tag       : test\n")
	fmt.Printf("  msgId     : %s\n", result.MsgID)
	fmt.Printf("  offset    : %d\n", result.QueueOffset)
	fmt.Printf("  queueId   : %d\n", result.MessageQueue.QueueId)
	fmt.Printf("  body      : %s\n", body)
}
