package user

import (
	"context"

	"github.com/Abhishek2095/interview/pkg/logger"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type UserService interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uint) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]User, error)
}

type userService struct {
	repo UserRepository
	log  logger.Logger
}

func NewUserService(repo UserRepository, log logger.Logger) UserService {
	return &userService{repo: repo, log: log}
}

func (s *userService) Create(ctx context.Context, u *User) error {
	if err := validate.Struct(u); err != nil {
		return err
	}
	return s.repo.Create(ctx, u)
}

func (s *userService) GetByID(ctx context.Context, id uint) (*User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) Update(ctx context.Context, u *User) error {
	if err := validate.Struct(u); err != nil {
		return err
	}
	return s.repo.Update(ctx, u)
}

func (s *userService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *userService) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}
