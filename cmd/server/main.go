package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gowork/internal/account"
	"gowork/internal/accounting"
	"gowork/internal/cashier"
	"gowork/internal/clearing"
	"gowork/internal/config"
	"gowork/internal/demo"
	"gowork/internal/event"
	internalmq "gowork/internal/mq"
	"gowork/internal/model"
	"gowork/internal/ops"
	"gowork/internal/pay"
	"gowork/internal/profitsharing"
	"gowork/internal/repository"
	"gowork/internal/rpcsvc"
	"gowork/internal/server"
	"gowork/internal/service"
	"gowork/pkg/db"
	"gowork/pkg/mq"
	"gowork/pkg/pool"
	npayservice "gowork/kitex_gen/npay/npayservice"
	userservice "gowork/kitex_gen/user/userservice"

	hertzserver "github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/network/netpoll"
	kitexserver "github.com/cloudwego/kitex/server"
)

func main() {
	cfg := config.Load()

	gormDB, err := db.NewMySQL(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	if err := gormDB.AutoMigrate(&model.User{}); err != nil {
		log.Printf("warn: automigrate users table: %v", err)
	}

	workers := pool.New("npay-worker", cfg.WorkerPoolCap)

	accountingSvc := accounting.NewService(gormDB)
	eventBus := event.NewBus(accountingSvc)

	accountSvc := account.NewService(gormDB, eventBus)
	channelRouter := pay.NewChannelRouter()
	paySvc := pay.NewService(gormDB, accountSvc, channelRouter)
	refundSvc := pay.NewRefundService(gormDB, accountSvc, paySvc)
	cashierSvc := cashier.NewService(gormDB, paySvc)
	clearingSvc := clearing.NewService(gormDB, accountSvc)
	opsSvc := ops.NewService(gormDB)
	psSvc := profitsharing.NewService(gormDB)
	psSvc.SetSettler(profitsharing.NewAccountSettlerBridge(accountSvc))
	psSvc.SetAccounting(profitsharing.NewAccountingBridge(accountingSvc))
	psSvc.SetAsyncSplit(cfg.SplitAsync)

	splitBridge := profitsharing.NewPaySplitBridge(psSvc)
	paySvc.SetSplitHook(splitBridge)
	refundSvc.SetSplitHook(splitBridge)
	demoSvc := demo.NewService(gormDB)
	notifySvc := pay.NewChannelNotifyService(gormDB, paySvc)

	var producer *mq.Producer
	var consumer *mq.Consumer
	if cfg.MQEnabled {
		producer, err = mq.NewProducer(cfg.RocketMQNameServer, cfg.RocketMQProducerGroup, cfg.RocketMQTopic)
		if err != nil {
			log.Printf("warn: rocketmq producer disabled: %v", err)
		} else {
			psSvc.SetPublisher(producer)
			log.Printf("rocketmq producer started topic=%s", cfg.RocketMQTopic)
		}
		npayConsumer := internalmq.NewNpayConsumer(workers, paySvc, psSvc, accountingSvc)
		consumer, err = mq.NewConsumer(cfg.RocketMQNameServer, cfg.RocketMQConsumerGroup, cfg.RocketMQTopic, npayConsumer.Handle)
		if err != nil {
			log.Printf("warn: rocketmq consumer disabled: %v", err)
		} else {
			log.Printf("rocketmq consumer started group=%s", cfg.RocketMQConsumerGroup)
		}
	}

	var userSvc *service.UserService
	if cfg.UserDemoEnabled {
		userRepo := repository.NewUserRepository(gormDB)
		userSvc = service.NewUserService(userRepo, producer, workers)
	}

	flushInterval, err := time.ParseDuration(cfg.BufferFlushInterval)
	if err != nil {
		flushInterval = 5 * time.Minute
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	accountingSvc.StartBufferFlushJob(ctx, flushInterval, 1, 500)

	handler := &server.Handler{
		Account: accountSvc, Pay: paySvc, Refund: refundSvc,
		Cashier: cashierSvc, Clearing: clearingSvc,
		Accounting: accountingSvc, Ops: opsSvc, Channel: notifySvc,
		ProfitSharing: psSvc, Demo: demoSvc, User: userSvc, MQProducer: producer,
	}

	h := hertzserver.Default(
		hertzserver.WithHostPorts(cfg.HTTPAddr),
		hertzserver.WithTransport(netpoll.NewTransporter),
	)
	server.RegisterRoutes(h, handler)

	npayAddr, err := net.ResolveTCPAddr("tcp", cfg.RPCAddr)
	if err != nil {
		log.Fatalf("resolve npay rpc addr: %v", err)
	}
	npayRPC := rpcsvc.NewNpayHandler(paySvc, psSvc)
	npayKitex := npayservice.NewServer(
		npayRPC,
		kitexserver.WithServiceAddr(npayAddr),
		kitexserver.WithMuxTransport(),
	)
	go func() {
		log.Printf("kitex NpayService on %s", cfg.RPCAddr)
		if err := npayKitex.Run(); err != nil {
			log.Fatalf("kitex npay: %v", err)
		}
	}()

	if cfg.UserDemoEnabled && userSvc != nil {
		userAddr, err := net.ResolveTCPAddr("tcp", cfg.UserRPCAddr)
		if err != nil {
			log.Fatalf("resolve user rpc addr: %v", err)
		}
		userKitex := userservice.NewServer(
			rpcsvc.NewUserServiceImpl(userSvc),
			kitexserver.WithServiceAddr(userAddr),
			kitexserver.WithMuxTransport(),
		)
		go func() {
			log.Printf("kitex UserService on %s", cfg.UserRPCAddr)
			if err := userKitex.Run(); err != nil {
				log.Fatalf("kitex user: %v", err)
			}
		}()
	}

	go func() {
		log.Printf("npay-financial HTTP on %s/api", cfg.HTTPAddr)
		h.Spin()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	cancel()
	if consumer != nil {
		_ = consumer.Close()
	}
	if producer != nil {
		_ = producer.Close()
	}
}
