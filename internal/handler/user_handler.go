package handler

import (
	"context"
	"net/http"
	"strconv"

	user "gowork/kitex_gen/user"
	"gowork/kitex_gen/user/userservice"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type UserHandler struct {
	client userservice.Client
}

func NewUserHandler(client userservice.Client) *UserHandler {
	return &UserHandler{client: client}
}

type createUserBody struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *UserHandler) CreateUser(ctx context.Context, c *app.RequestContext) {
	var body createUserBody
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, utils.H{"error": "invalid request body"})
		return
	}

	resp, err := h.client.CreateUser(ctx, &user.CreateUserRequest{
		Name:  body.Name,
		Email: body.Email,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp.GetUser())
}

func (h *UserHandler) GetUser(ctx context.Context, c *app.RequestContext) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.H{"error": "invalid user id"})
		return
	}

	resp, err := h.client.GetUser(ctx, &user.GetUserRequest{Id: id})
	if err != nil {
		c.JSON(http.StatusNotFound, utils.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp.GetUser())
}

func (h *UserHandler) ListUsers(ctx context.Context, c *app.RequestContext) {
	resp, err := h.client.ListUsers(ctx, &user.ListUsersRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.H{"users": resp.GetUsers()})
}

func (h *UserHandler) Health(ctx context.Context, c *app.RequestContext) {
	c.JSON(http.StatusOK, utils.H{"status": "ok"})
}
