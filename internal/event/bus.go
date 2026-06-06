package event

import (
	"gowork/internal/common"
)

type Publisher interface {
	Publish(event common.AccountTransactionEvent)
}

type Listener interface {
	OnAccountTransaction(event common.AccountTransactionEvent)
}

type Bus struct {
	listeners []Listener
}

func NewBus(listeners ...Listener) *Bus {
	return &Bus{listeners: listeners}
}

func (b *Bus) Publish(event common.AccountTransactionEvent) {
	for _, l := range b.listeners {
		l.OnAccountTransaction(event)
	}
}
