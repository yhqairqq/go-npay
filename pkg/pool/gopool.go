package pool

import (
	"context"
	"log"

	"github.com/bytedance/gopkg/util/gopool"
)

type WorkerPool struct {
	gopool.Pool
}

func New(name string, cap int32) *WorkerPool {
	p := gopool.NewPool(name, cap, gopool.NewConfig())
	p.SetPanicHandler(func(ctx context.Context, r interface{}) {
		log.Printf("[gopool:%s] panic recovered: %v", name, r)
	})
	return &WorkerPool{Pool: p}
}
