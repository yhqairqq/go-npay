package server

import (
	"context"
	"net/http"
	"strconv"

	"gowork/internal/common"
	"gowork/internal/demo"
	"gowork/internal/dto"
	"gowork/internal/model"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/shopspring/decimal"
)

// --- Internal Account ---

func (h *Handler) ListInternalAccounts(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Account.ListInternalAccounts(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) GetInternalAccount(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	acc, err := h.Account.GetInternalAccount(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, acc)
}

func (h *Handler) OpenInternalAccount(ctx context.Context, c *app.RequestContext) {
	var acc model.AccInternalAccount
	if err := c.BindJSON(&acc); err != nil {
		h.fail(c, err)
		return
	}
	out, err := h.Account.OpenInternalAccount(ctx, &acc)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, out)
}

func (h *Handler) InternalTrans(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.AccountTransRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	flow, err := h.Account.InternalTrans(ctx, uint(id), req)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, flow)
}

// --- Accounting Admin ---

func (h *Handler) ListPeriods(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Accounting.ListPeriods(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) ClosePeriod(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	year, _ := strconv.Atoi(c.Query("year"))
	month, _ := strconv.Atoi(c.Query("month"))
	operator := c.Query("operator")
	if operator == "" {
		operator = "system"
	}
	p, err := h.Accounting.ClosePeriod(ctx, uint(bookID), year, month, operator)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, p)
}

func (h *Handler) ListTemplates(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Accounting.ListTemplates(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) GetTemplate(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	detail, err := h.Accounting.GetTemplateDetail(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, detail)
}

func (h *Handler) ListLedgerBalances(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	year, _ := strconv.Atoi(c.Query("year"))
	month, _ := strconv.Atoi(c.Query("month"))
	list, err := h.Accounting.ListLedgerBalances(ctx, uint(bookID), year, month)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) ListAuditLogs(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Accounting.ListAuditLogs(ctx, uint(bookID), c.Query("bizType"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

type manualVoucherReq struct {
	Voucher model.AcctVoucher        `json:"voucher"`
	Entries []model.AcctVoucherEntry `json:"entries"`
}

func (h *Handler) CreateManualVoucher(ctx context.Context, c *app.RequestContext) {
	var req manualVoucherReq
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	v, err := h.Accounting.CreateManualVoucher(ctx, req.Voucher, req.Entries)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, v)
}

// --- Ops Extended ---

func (h *Handler) SaveMerchant(ctx context.Context, c *app.RequestContext) {
	var m model.OpsMerchant
	if err := c.BindJSON(&m); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.Ops.SaveMerchant(ctx, &m); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, m)
}

func (h *Handler) GetMerchant(ctx context.Context, c *app.RequestContext) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	m, err := h.Ops.GetMerchant(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, m)
}

func (h *Handler) ListSceneCodes(ctx context.Context, c *app.RequestContext) {
	list, err := h.Ops.ListSceneCodes(ctx)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) ListAgreementTemplates(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Ops.ListAgreementTemplates(ctx, uint(bookID), c.Query("agreementType"))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) ListContractTemplates(ctx context.Context, c *app.RequestContext) {
	bookID, _ := strconv.ParseUint(c.Query("bookId"), 10, 64)
	list, err := h.Ops.ListContractTemplates(ctx, uint(bookID))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, list)
}

func (h *Handler) PreviewContract(ctx context.Context, c *app.RequestContext) {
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

// --- Demo Extended ---

func (h *Handler) DemoOpenAccount(ctx context.Context, c *app.RequestContext) {
	var req struct {
		AccountNo string          `json:"accountNo"`
		Balance   decimal.Decimal `json:"balance"`
	}
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	acc, err := h.Demo.OpenLocalAccount(ctx, req.AccountNo, req.Balance)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, acc)
}

func (h *Handler) DemoChangeBalance(ctx context.Context, c *app.RequestContext) {
	var req struct {
		AccountNo string          `json:"accountNo"`
		Direction string          `json:"direction"`
		Amount    decimal.Decimal `json:"amount"`
	}
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	acc, err := h.Demo.ChangeLocalBalance(ctx, req.AccountNo, req.Direction, req.Amount)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, acc)
}

func (h *Handler) DemoSeataRollback(ctx context.Context, c *app.RequestContext) {
	var req dto.DemoTransferRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	result, err := h.Demo.SeataTransferRollbackDemo(ctx, demo.TransferRequest{
		FromAccountNo: req.FromAccountNo, ToAccountNo: req.ToAccountNo,
		Amount: req.Amount, BizNo: req.BizNo,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, result)
}

func (h *Handler) DemoMqSend(ctx context.Context, c *app.RequestContext) {
	var req demo.MqSendRequest
	if err := c.BindJSON(&req); err != nil {
		h.fail(c, err)
		return
	}
	if h.MQProducer == nil {
		h.fail(c, common.NewBizError(503, "MQ 未启用"))
		return
	}
	if err := h.Demo.MqSend(ctx, h.MQProducer, req); err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, utils.H{"sent": true, "tag": req.Tag})
}

func (h *Handler) CashierIndex(_ context.Context, c *app.RequestContext) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, cashierHTML)
}

const cashierHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>npay 收银台</title>
  <style>
    body { font-family: system-ui, sans-serif; max-width: 480px; margin: 2rem auto; padding: 0 1rem; }
    .card { border: 1px solid #ddd; border-radius: 8px; padding: 1.5rem; }
    button { width: 100%; padding: 0.75rem; margin-top: 0.5rem; font-size: 1rem; cursor: pointer; }
    .status { margin-top: 1rem; color: #666; }
  </style>
</head>
<body>
  <div class="card">
    <h2>npay 收银台</h2>
    <p>会话 Token: <code id="token"></code></p>
    <p>金额: <strong id="amount">-</strong></p>
    <button onclick="pay('BALANCE')">余额支付</button>
    <button onclick="pay('MOCK')">MOCK 支付</button>
    <div class="status" id="status">等待支付</div>
  </div>
  <script>
    const params = new URLSearchParams(location.search);
    const token = params.get('token') || '';
    document.getElementById('token').textContent = token || '(无 token，请通过 checkout 获取)';
    async function load() {
      if (!token) return;
      const r = await fetch('/api/cashier/session/' + token);
      const j = await r.json();
      if (j.code === 0 && j.data) document.getElementById('status').textContent = '状态: ' + j.data.status;
    }
    async function pay(channel) {
      if (!token) { alert('缺少 token'); return; }
      const r = await fetch('/api/cashier/session/' + token + '/pay', {
        method: 'POST', headers: {'Content-Type':'application/json'},
        body: JSON.stringify({channelCode: channel})
      });
      const j = await r.json();
      document.getElementById('status').textContent = JSON.stringify(j.data || j);
      if (channel === 'MOCK') poll();
    }
    async function poll() {
      for (let i = 0; i < 30; i++) {
        await new Promise(r => setTimeout(r, 2000));
        const r = await fetch('/api/cashier/session/' + token + '/result');
        const j = await r.json();
        if (j.code === 0 && j.data) {
          document.getElementById('status').textContent = '轮询: ' + (j.data.payStatus || j.data.status);
          if (j.data.payStatus === 'SUCCESS' || j.data.status === 'COMPLETED') break;
        }
      }
    }
    load();
  </script>
</body>
</html>`
