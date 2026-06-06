package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"gowork/internal/model"
	"gowork/internal/repository"
	"gowork/pkg/mq"
	"gowork/pkg/pool"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidInput = errors.New("name and email are required")
)

type UserCreatedEvent struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserService struct {
	repo     *repository.UserRepository
	producer *mq.Producer
	workers  *pool.WorkerPool
}

func NewUserService(repo *repository.UserRepository, producer *mq.Producer, workers *pool.WorkerPool) *UserService {
	return &UserService{repo: repo, producer: producer, workers: workers}
}

func (s *UserService) CreateUser(ctx context.Context, name, email string) (*model.User, error) {
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}
	user := &model.User{Name: name, Email: email}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	if s.producer != nil && s.workers != nil {
		event := UserCreatedEvent{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		}
		body, err := json.Marshal(event)
		if err != nil {
			return nil, fmt.Errorf("marshal user event: %w", err)
		}
		s.workers.CtxGo(ctx, func() {
			if err := s.producer.Send(ctx, "user_created", body); err != nil {
				log.Printf("[gopool] send user_created mq failed: user_id=%d err=%v", event.ID, err)
			}
		})
	}

	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id uint) (*model.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]model.User, error) {
	return s.repo.List(ctx)
}
