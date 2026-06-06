package config

import (
	"os"
	"strconv"
)

type Config struct {
	MySQLDSN              string
	HTTPAddr              string
	RPCAddr               string
	RocketMQNameServer    string
	RocketMQTopic         string
	RocketMQProducerGroup string
	RocketMQConsumerGroup string
	WorkerPoolCap         int32
	MQEnabled             bool
	SplitAsync            bool
	BufferFlushInterval   string
	UserDemoEnabled       bool
	UserRPCAddr           string
}

func Load() *Config {
	return &Config{
		MySQLDSN:              getEnv("MYSQL_DSN", "root:yhq123@tcp(192.168.0.107:3306)/npay?charset=utf8mb4&parseTime=True&loc=Local"),
		HTTPAddr:              getEnv("HTTP_ADDR", ":8080"),
		RPCAddr:               getEnv("RPC_ADDR", ":8888"),
		RocketMQNameServer:    getEnv("ROCKETMQ_NAMESERVER", "192.168.0.107:9876"),
		RocketMQTopic:         getEnv("ROCKETMQ_TOPIC", "TestTopic"),
		RocketMQProducerGroup: getEnv("ROCKETMQ_PRODUCER_GROUP", "gowork-producer"),
		RocketMQConsumerGroup: getEnv("ROCKETMQ_CONSUMER_GROUP", "gowork-consumer"),
		WorkerPoolCap:         getEnvInt32("WORKER_POOL_CAP", 1000),
		MQEnabled:             getEnvBool("MQ_ENABLED", true),
		SplitAsync:            getEnvBool("SPLIT_ASYNC", false),
		BufferFlushInterval:   getEnv("BUFFER_FLUSH_INTERVAL", "5m"),
		UserDemoEnabled:       getEnvBool("USER_DEMO_ENABLED", true),
		UserRPCAddr:           getEnv("USER_RPC_ADDR", ":8889"),
	}
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "TRUE" || v == "yes"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt32(key string, fallback int32) int32 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return fallback
	}
	return int32(n)
}
