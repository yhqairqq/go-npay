package rpcsvc

import (
	"context"
	"errors"

	"gowork/internal/model"
	"gowork/internal/service"
	user "gowork/kitex_gen/user"
)

type UserServiceImpl struct {
	svc *service.UserService
}

func NewUserServiceImpl(svc *service.UserService) *UserServiceImpl {
	return &UserServiceImpl{svc: svc}
}

func (s *UserServiceImpl) CreateUser(ctx context.Context, req *user.CreateUserRequest) (*user.CreateUserResponse, error) {
	u, err := s.svc.CreateUser(ctx, req.GetName(), req.GetEmail())
	if err != nil {
		return nil, err
	}
	return &user.CreateUserResponse{
		User: toRPCUser(u),
	}, nil
}

func (s *UserServiceImpl) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	u, err := s.svc.GetUser(ctx, uint(req.GetId()))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return nil, err
		}
		return nil, err
	}
	return &user.GetUserResponse{
		User: toRPCUser(u),
	}, nil
}

func (s *UserServiceImpl) ListUsers(ctx context.Context, _ *user.ListUsersRequest) (*user.ListUsersResponse, error) {
	users, err := s.svc.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	rpcUsers := make([]*user.User, 0, len(users))
	for i := range users {
		rpcUsers = append(rpcUsers, toRPCUser(&users[i]))
	}
	return &user.ListUsersResponse{Users: rpcUsers}, nil
}

func toRPCUser(u *model.User) *user.User {
	return &user.User{
		Id:        int64(u.ID),
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Unix(),
	}
}
