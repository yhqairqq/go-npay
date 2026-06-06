package server

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"gowork/internal/account"
	"gowork/internal/accounting"
	"gowork/internal/cashier"
	"gowork/internal/clearing"
	"gowork/internal/common"
	"gowork/internal/demo"
	"gowork/internal/dto"
	"gowork/internal/model"
	"gowork/internal/ops"
	"gowork/internal/pay"
	"gowork/internal/profitsharing"
	"gowork/internal/service"

	"gowork/pkg/mq"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type Handler struct {
	Account       *account.Service
	Pay           *pay.Service
	Refund        *pay.RefundService
	Cashier       *cashier.Service
	Clearing      *clearing.Service
	Accounting    *accounting.Service
	Ops           *ops.Service
	Channel       *pay.ChannelNotifyService
	ProfitSharing *profitsharing.Service
	Demo          *demo.Service
	User          *service.UserService
	MQProducer    *mq.Producer
}

func (h *Handler) ok(c *app.RequestContext, data any) {
	c.JSON(http.StatusOK, common.Ok(data))
}

func (h *Handler) fail(c *app.RequestContext, err error) {
	if biz, ok := err.(*common.BizError); ok {
		c.JSON(http.StatusOK, common.Fail(biz.Code, biz.Message))
		return
	}
	c.JSON(http.StatusOK, common.Fail(500, err.Error()))
}

func (h *Handler) Health(_ context.Context, c *app.RequestContext) {
	h.ok(c, utils.H{"status": "ok"})
}

// --- Account ---

func (h *Handler) OpenCustomer(ctx context.Context, c *app.RequestContext) {
	var req model.AccCustomerAccount
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	acc, err := h.Account.OpenCustomer(ctx, &req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, acc)
}

func (h *Handler) GetCustomer(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	acc, err := h.Account.GetCustomer(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, acc)
}

func (h *Handler) CustomerBalance(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	bal, err := h.Account.GetBalance(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, bal)
}

func (h *Handler) CustomerTrans(ctx context.Context, c *app.RequestContext) {
	var req dto.AccountTransRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	flow, err := h.Account.Trans(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, flow)
}

func (h *Handler) CustomerTransfer(ctx context.Context, c *app.RequestContext) {
	var req dto.AccountTransferRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.Account.Transfer(ctx, req); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, nil)
}

func (h *Handler) CustomerFlows(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	flows, err := h.Account.ListFlows(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, flows)
}

func (h *Handler) Freeze(ctx context.Context, c *app.RequestContext) {
	var req dto.AccountFreezeRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	f, err := h.Account.Freeze(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, f)
}

func (h *Handler) Unfreeze(ctx context.Context, c *app.RequestContext) {
	var req dto.AccountUnfreezeRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	f, err := h.Account.Unfreeze(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, f)
}

// --- Pay ---

func (h *Handler) PayCreate(ctx context.Context, c *app.RequestContext) {
	var req dto.PayCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	order, err := h.Pay.CreateAndPay(ctx, req, nil, "")
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, order)
}

func (h *Handler) PayGet(ctx context.Context, c *app.RequestContext) {
	order, err := h.Pay.Get(ctx, c.Param("payOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, order)
}

func (h *Handler) PayList(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Query("payerAccountId"), 10, 64)
	orders, err := h.Pay.ListByPayer(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, orders)
}

func (h *Handler) RefundCreate(ctx context.Context, c *app.RequestContext) {
	var req dto.RefundCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	refund, err := h.Refund.CreateRefund(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, refund)
}

func (h *Handler) RefundGet(ctx context.Context, c *app.RequestContext) {
	refund, err := h.Refund.Get(ctx, c.Param("refundOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, refund)
}

func (h *Handler) RefundList(ctx context.Context, c *app.RequestContext) {
	list, err := h.Refund.ListByPayOrder(ctx, c.Query("payOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

// --- Cashier ---

func (h *Handler) CashierCheckout(ctx context.Context, c *app.RequestContext) {
	var req dto.TradeCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	vo, err := h.Cashier.Checkout(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierMicropay(ctx context.Context, c *app.RequestContext) {
	var req dto.CashierMicropayRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	vo, err := h.Cashier.Micropay(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierPay(ctx context.Context, c *app.RequestContext) {
	var req dto.CashierPayRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	vo, err := h.Cashier.Pay(ctx, c.Param("token"), req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierGetSession(ctx context.Context, c *app.RequestContext) {
	vo, err := h.Cashier.GetSession(ctx, c.Param("token"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierQueryTrade(ctx context.Context, c *app.RequestContext) {
	vo, err := h.Cashier.QueryByTrade(ctx, c.Param("tradeOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierQueryPay(ctx context.Context, c *app.RequestContext) {
	vo, err := h.Cashier.QueryByPay(ctx, c.Param("payOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierCloseTrade(ctx context.Context, c *app.RequestContext) {
	vo, err := h.Cashier.CloseTrade(ctx, c.Param("tradeOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierCreateTrade(ctx context.Context, c *app.RequestContext) {
	var req dto.TradeCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	trade, err := h.Cashier.CreateTrade(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, trade)
}

func (h *Handler) CashierGetTrade(ctx context.Context, c *app.RequestContext) {
	vo, err := h.Cashier.QueryByTrade(ctx, c.Param("tradeOrderNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

func (h *Handler) CashierOpenSession(ctx context.Context, c *app.RequestContext) {
	var req dto.TradeCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	session, err := h.Cashier.OpenSession(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, session)
}

func (h *Handler) CashierPollResult(ctx context.Context, c *app.RequestContext) {
	vo, err := h.Cashier.PollResult(ctx, c.Param("token"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vo)
}

// --- Clearing ---

func (h *Handler) CreateBatch(ctx context.Context, c *app.RequestContext) {
	var req struct {
		BookID       uint   `json:"bookId"`
		ClearingDate string `json:"clearingDate"`
	}
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	batch, err := h.Clearing.CreateBatch(ctx, req.BookID, parseDate(req.ClearingDate))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, batch)
}

func (h *Handler) Settle(ctx context.Context, c *app.RequestContext) {
	var req dto.SettlementRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	order, err := h.Clearing.Settle(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, order)
}

func (h *Handler) ListSettlements(ctx context.Context, c *app.RequestContext) {
	batchID, _ := strconv.ParseUint(c.Query("batchId"), 10, 64)
	list, err := h.Clearing.ListSettlements(ctx, uint(batchID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

// --- Accounting ---

func (h *Handler) PostingPreview(ctx context.Context, c *app.RequestContext) {
	var req dto.RuleEngineRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.Accounting.Preview(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) PostingExecute(ctx context.Context, c *app.RequestContext) {
	var req dto.RuleEngineRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.Accounting.Execute(ctx, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) FlushBuffer(ctx context.Context, c *app.RequestContext) {
	var req struct {
		BookID uint `json:"bookId"`
		Limit  int  `json:"limit"`
	}
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	count, err := h.Accounting.FlushBuffer(ctx, req.BookID, req.Limit)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, utils.H{"flushed": count})
}

func (h *Handler) ListBooks(ctx context.Context, c *app.RequestContext) {
	books, err := h.Accounting.ListBooks(ctx)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, books)
}

func (h *Handler) ListSubjects(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	subjects, err := h.Accounting.ListSubjects(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, subjects)
}

func (h *Handler) ListVouchers(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	vouchers, err := h.Accounting.ListVouchers(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, vouchers)
}

func (h *Handler) GetVoucher(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	detail, err := h.Accounting.GetVoucherDetail(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

func (h *Handler) SubmitVoucher(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.VoucherActionRequest
	_ = c.BindJSON(&req)
	operator := req.Operator
	if operator == "" {
		operator = "operator"
	}
	v, err := h.Accounting.SubmitVoucher(ctx, uint(id), operator)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, v)
}

func (h *Handler) ApproveVoucher(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.VoucherActionRequest
	_ = c.BindJSON(&req)
	reviewer := req.Operator
	if reviewer == "" {
		reviewer = "reviewer"
	}
	v, err := h.Accounting.ApproveVoucher(ctx, uint(id), reviewer)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, v)
}

func (h *Handler) PostVoucher(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.VoucherActionRequest
	_ = c.BindJSON(&req)
	poster := req.Operator
	if poster == "" {
		poster = "poster"
	}
	v, err := h.Accounting.PostVoucher(ctx, uint(id), poster)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, v)
}

func (h *Handler) VoidVoucher(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.VoucherActionRequest
	_ = c.BindJSON(&req)
	operator := req.Operator
	if operator == "" {
		operator = "operator"
	}
	v, err := h.Accounting.VoidVoucher(ctx, uint(id), operator)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, v)
}

func (h *Handler) ReverseVoucher(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.VoucherActionRequest
	_ = c.BindJSON(&req)
	operator := req.Operator
	if operator == "" {
		operator = "operator"
	}
	detail, err := h.Accounting.ReverseVoucher(ctx, uint(id), operator)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

// --- Profit Sharing ---

func (h *Handler) ProfitSharingPreview(ctx context.Context, c *app.RequestContext) {
	var req dto.ProfitSharingPreviewRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.ProfitSharing.Preview(ctx, buildSplitContext(req))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) ProfitSharingExecute(ctx context.Context, c *app.RequestContext) {
	var req dto.ProfitSharingExecuteRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	sc := buildSplitContext(req.ProfitSharingPreviewRequest)
	sc.BizNo = req.BizNo
	sc.PayOrderNo = req.PayOrderNo
	sc.IdempotentKey = req.IdempotentKey
	detail, err := h.ProfitSharing.Execute(ctx, sc)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

func (h *Handler) GetSplitOrder(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	detail, err := h.ProfitSharing.GetSplitOrder(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

func (h *Handler) ListSplitOrders(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.ProfitSharing.ListSplitOrders(ctx, uint(bookID), c.Query("bizNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) ReverseSplit(ctx context.Context, c *app.RequestContext) {
	var req dto.SplitReverseRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.ProfitSharing.Reverse(ctx, profitsharing.ReverseRequest{
		OriginalSplitNo: req.OriginalSplitNo,
		RefundBizNo:     req.RefundBizNo,
		RefundAmount:    req.RefundAmount,
		FullRefund:      req.FullRefund,
		IdempotentKey:   req.IdempotentKey,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) GetSplitRefund(ctx context.Context, c *app.RequestContext) {
	refundNo := c.Param("refundNo")
	result, err := h.ProfitSharing.GetReverse(ctx, refundNo)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func buildSplitContext(req dto.ProfitSharingPreviewRequest) profitsharing.SplitContext {
	return profitsharing.SplitContext{
		BookID: req.BookID, MerchantID: req.MerchantID, BizNo: req.BizNo,
		PayOrderNo: req.PayOrderNo, IdempotentKey: req.IdempotentKey,
		ProductType: req.ProductType, ChannelCode: req.ChannelCode,
		ActivityID: req.ActivityID, RegionCode: req.RegionCode, TxnAmount: req.TxnAmount,
		OrderOriginAmount: req.OrderOriginAmount, ChannelFeeAmount: req.ChannelFeeAmount,
		BizTime: time.Now(),
	}
}

func (h *Handler) ListPsParties(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.ProfitSharing.ListParties(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) GetPsParty(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	p, err := h.ProfitSharing.GetParty(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, p)
}

func (h *Handler) SavePsParty(ctx context.Context, c *app.RequestContext) {
	var p model.PsParty
	if err := c.BindJSON(&p); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.ProfitSharing.SaveParty(ctx, &p); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, p)
}

func (h *Handler) ListPsRuleSets(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.ProfitSharing.ListRuleSets(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) GetPsRuleSet(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	detail, err := h.ProfitSharing.GetRuleSetFull(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

func (h *Handler) SavePsRuleSet(ctx context.Context, c *app.RequestContext) {
	var rs model.PsRuleSet
	if err := c.BindJSON(&rs); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.ProfitSharing.SaveRuleSet(ctx, &rs); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, rs)
}

func (h *Handler) SavePsRuleSetFull(ctx context.Context, c *app.RequestContext) {
	var req profitsharing.RuleSetSaveRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	rs, err := h.ProfitSharing.SaveRuleSetFull(ctx, &req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, rs)
}

func (h *Handler) ValidatePsRuleSet(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	result, err := h.ProfitSharing.ValidateRuleSet(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) PublishPsRuleSet(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	rs, err := h.ProfitSharing.PublishRuleSet(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, rs)
}

// --- Ops ---

func (h *Handler) ListMerchants(ctx context.Context, c *app.RequestContext) {
	list, err := h.Ops.ListMerchants(ctx)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) ListAgreements(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	merchantIDStr := c.Query("merchantId")
	var merchantID *uint
	if merchantIDStr != "" {
		id, _ := strconv.ParseUint(merchantIDStr, 10, 64)
		uid := uint(id)
		merchantID = &uid
	}
	list, err := h.Ops.ListAgreements(ctx, uint(bookID), merchantID, c.Query("agreementType"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) GetAgreement(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	detail, err := h.Ops.GetAgreementDetail(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

func (h *Handler) SaveAgreement(ctx context.Context, c *app.RequestContext) {
	var ag model.OpsMerchantAgreement
	if err := c.BindJSON(&ag); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.Ops.SaveAgreement(ctx, &ag); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, ag)
}

func (h *Handler) ActivateAgreement(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	ag, err := h.Ops.ActivateAgreement(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, ag)
}

func (h *Handler) ListContracts(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Ops.ListContracts(ctx, uint(bookID), c.Query("contractType"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) GetContract(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	contract, err := h.Ops.GetContract(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, contract)
}

func (h *Handler) SaveContract(ctx context.Context, c *app.RequestContext) {
	var contract model.OpsContract
	if err := c.BindJSON(&contract); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.Ops.SaveContract(ctx, &contract); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, contract)
}

func (h *Handler) RenderContract(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.ContractRenderRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	content, err := h.Ops.RenderContract(ctx, uint(id), req.Params)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, utils.H{"content": content})
}

func (h *Handler) ActivateContract(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	contract, err := h.Ops.ActivateContract(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, contract)
}

// --- Demo ---

func (h *Handler) DemoSeataTransfer(ctx context.Context, c *app.RequestContext) {
	var req dto.DemoTransferRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.Demo.SeataTransfer(ctx, demo.TransferRequest{
		FromAccountNo: req.FromAccountNo, ToAccountNo: req.ToAccountNo,
		Amount: req.Amount, BizNo: req.BizNo,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) DemoXTSTransfer(ctx context.Context, c *app.RequestContext) {
	var req dto.DemoTransferRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.Demo.XTSTransfer(ctx, demo.TransferRequest{
		FromAccountNo: req.FromAccountNo, ToAccountNo: req.ToAccountNo,
		Amount: req.Amount, BizNo: req.BizNo,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) DemoXTSTry(ctx context.Context, c *app.RequestContext) {
	var req dto.DemoTransferRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	ctx2, err := h.Demo.XTSTryOnly(ctx, demo.TransferRequest{
		FromAccountNo: req.FromAccountNo, ToAccountNo: req.ToAccountNo,
		Amount: req.Amount, BizNo: req.BizNo,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, ctx2)
}

func (h *Handler) DemoXTSConfirm(ctx context.Context, c *app.RequestContext) {
	bizNo := c.Param("bizNo")
	result, err := h.Demo.XTSConfirmOnly(ctx, bizNo)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) DemoXTSCancel(ctx context.Context, c *app.RequestContext) {
	bizNo := c.Param("bizNo")
	result, err := h.Demo.XTSCancelOnly(ctx, bizNo)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) DemoXTSStatus(ctx context.Context, c *app.RequestContext) {
	ctx2, err := h.Demo.XTSGetStatus(ctx, c.Param("bizNo"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, ctx2)
}

func (h *Handler) DemoListAccounts(ctx context.Context, c *app.RequestContext) {
	list, err := h.Demo.ListDemoAccounts(ctx)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

// --- Channel ---

func (h *Handler) ChannelNotify(ctx context.Context, c *app.RequestContext) {
	var payload dto.ChannelNotifyPayload
	if err := c.BindJSON(&payload); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.Channel.HandleNotify(ctx, c.Param("channelCode"), payload); err != nil {
		h.fail(c, err)
		return
	}
	c.String(http.StatusOK, "OK")
}

func parseDate(s string) time.Time {
	if s == "" {
		return time.Now()
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Now()
	}
	return t
}
