package profitsharing

import (
	"context"
	"encoding/json"
)

type MessagePublisher interface {
	Send(ctx context.Context, tag string, body []byte) error
}

const TagSplitExecute = "SPLIT_EXECUTE"

type splitExecuteMsg struct {
	PayOrderNo string `json:"payOrderNo"`
}

func (s *Service) SetPublisher(pub MessagePublisher) {
	s.publisher = pub
}

func (s *Service) SetAsyncSplit(async bool) {
	s.asyncSplit = async
}

func (s *Service) EnqueueSplitForPayOrder(ctx context.Context, payOrderNo string) error {
	if s.publisher == nil {
		return nil
	}
	body, _ := json.Marshal(splitExecuteMsg{PayOrderNo: payOrderNo})
	return s.publisher.Send(ctx, TagSplitExecute, body)
}
