package server

import (
	"context"
	"net/http"
	"strconv"

	"gowork/internal/common"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

func (h *Handler) DemoCreateUser(ctx context.Context, c *app.RequestContext) {
	if h.User == nil {
		h.fail(c, common.NewBizError(503, "User demo 未启用"))
		return
	}
	var body struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := c.BindJSON(&body); err != nil {
		h.fail(c, err)
		return
	}
	u, err := h.User.CreateUser(ctx, body.Name, body.Email)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, common.Ok(u))
}

func (h *Handler) DemoGetUser(ctx context.Context, c *app.RequestContext) {
	if h.User == nil {
		h.fail(c, common.NewBizError(503, "User demo 未启用"))
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	u, err := h.User.GetUser(ctx, uint(id))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, u)
}

func (h *Handler) DemoListUsers(ctx context.Context, c *app.RequestContext) {
	if h.User == nil {
		h.fail(c, common.NewBizError(503, "User demo 未启用"))
		return
	}
	list, err := h.User.ListUsers(ctx)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.ok(c, utils.H{"users": list})
}
