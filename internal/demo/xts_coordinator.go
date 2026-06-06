package demo

import (
	"context"
	"encoding/json"
	"sync"

	"gowork/internal/common"
	"gowork/internal/model"
)

type XtsStatus string

const (
	XtsTrying    XtsStatus = "TRYING"
	XtsCommitted XtsStatus = "COMMITTED"
	XtsCancelled XtsStatus = "CANCELLED"
)

type XtsContext struct {
	XtsID   string          `json:"xtsId"`
	BizNo   string          `json:"bizNo"`
	Status  XtsStatus       `json:"status"`
	Request TransferRequest `json:"request"`
}

type Coordinator struct {
	mu   sync.RWMutex
	txns map[string]*XtsContext
}

func NewCoordinator() *Coordinator {
	return &Coordinator{txns: make(map[string]*XtsContext)}
}

func (c *Coordinator) begin(bizNo string, req TransferRequest) *XtsContext {
	c.mu.Lock()
	defer c.mu.Unlock()
	xtsID := "XTS-" + bizNo
	ctx := &XtsContext{XtsID: xtsID, BizNo: bizNo, Status: XtsTrying, Request: req}
	c.txns[xtsID] = ctx
	return ctx
}

func (c *Coordinator) get(xtsID string) (*XtsContext, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ctx, ok := c.txns[xtsID]
	if !ok {
		return nil, common.NewBizError(404, "XTS 事务不存在")
	}
	cp := *ctx
	return &cp, nil
}

func (c *Coordinator) getByBizNo(bizNo string) (*XtsContext, error) {
	return c.get("XTS-" + bizNo)
}

func (c *Coordinator) setStatus(bizNo string, status XtsStatus) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx, ok := c.txns["XTS-"+bizNo]; ok {
		ctx.Status = status
	}
}

func (s *Service) coordinator() *Coordinator {
	if s.xts == nil {
		s.xts = NewCoordinator()
	}
	return s.xts
}

func (s *Service) XTSTryOnly(ctx context.Context, req TransferRequest) (*XtsContext, error) {
	ctx2 := s.coordinator().begin(req.BizNo, req)
	result, err := s.XTSTry(ctx, req)
	if err != nil {
		_, _ = s.XTSCancel(ctx, req.BizNo)
		s.coordinator().setStatus(req.BizNo, XtsCancelled)
		return nil, err
	}
	ctx2.Status = XtsStatus(result.Status)
	return s.coordinator().getByBizNo(req.BizNo)
}

func (s *Service) XTSConfirmOnly(ctx context.Context, bizNo string) (*TransferResult, error) {
	result, err := s.XTSConfirm(ctx, bizNo)
	if err != nil {
		return nil, err
	}
	s.coordinator().setStatus(bizNo, XtsCommitted)
	return result, nil
}

func (s *Service) XTSCancelOnly(ctx context.Context, bizNo string) (*TransferResult, error) {
	result, err := s.XTSCancel(ctx, bizNo)
	if err != nil {
		return nil, err
	}
	s.coordinator().setStatus(bizNo, XtsCancelled)
	return result, nil
}

func (s *Service) XTSGetStatus(ctx context.Context, bizNo string) (*XtsContext, error) {
	if ctx2, err := s.coordinator().getByBizNo(bizNo); err == nil {
		return ctx2, nil
	}
	txNo := "XTS_" + bizNo
	var txRec model.DemoMqLocalTx
	if err := s.db.WithContext(ctx).Where("tx_no = ?", txNo).First(&txRec).Error; err != nil {
		return nil, common.NewBizError(404, "XTS 事务不存在")
	}
	var req TransferRequest
	_ = json.Unmarshal([]byte(txRec.MessageBody), &req)
	status := XtsTrying
	switch txRec.State {
	case "COMMITTED":
		status = XtsCommitted
	case "ROLLBACK":
		status = XtsCancelled
	}
	return &XtsContext{
		XtsID: "XTS-" + bizNo, BizNo: bizNo, Status: status, Request: req,
	}, nil
}
