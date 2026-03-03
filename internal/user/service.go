package user

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
)

var validate = validator.New()

// CreateInput holds the data needed to create a user.
type CreateInput struct {
	Name  string `validate:"required,min=2,max=100"`
	Email string `validate:"required,email"`
}

// UpdateInput holds the data needed to update a user.
type UpdateInput struct {
	Name  string `validate:"required,min=2,max=100"`
	Email string `validate:"required,email"`
}

// UserService defines the business operations for users.
type UserService interface {
	Create(ctx context.Context, input CreateInput) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	Update(ctx context.Context, id string, input UpdateInput) (*User, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo UserRepository
}

// NewService creates a new UserService backed by the given repository.
func NewService(repo UserRepository) UserService {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, input CreateInput) (*User, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	u := &User{
		Name:  input.Name,
		Email: input.Email,
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NewNotFound("user")
		}
		return nil, err
	}
	return u, nil
}

func (s *service) Update(ctx context.Context, id string, input UpdateInput) (*User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NewNotFound("user")
		}
		return nil, err
	}

	if err := validate.Struct(input); err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	u.Name = input.Name
	u.Email = input.Email

	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperr.NewNotFound("user")
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}
