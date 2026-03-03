package group

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
)

var validate = validator.New()

// CreateInput holds the data needed to create a group.
type CreateInput struct {
	Name    string   `validate:"required,min=2,max=100"`
	Members []string `validate:"required,min=1"`
}

// UpdateInput holds the data needed to update a group.
type UpdateInput struct {
	Name    string   `validate:"required,min=2,max=100"`
	Members []string `validate:"required,min=1"`
}

// GroupService defines the business operations for groups.
type GroupService interface {
	Create(ctx context.Context, input CreateInput) (*Group, error)
	List(ctx context.Context) ([]Group, error)
	GetByID(ctx context.Context, id string) (*Group, error)
	Update(ctx context.Context, id string, input UpdateInput) (*Group, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo GroupRepository
}

// NewService creates a new GroupService backed by the given repository.
func NewService(repo GroupRepository) GroupService {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, input CreateInput) (*Group, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	g := &Group{
		Name:    input.Name,
		Members: toGroupMembers(input.Members),
	}

	if err := s.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *service) List(ctx context.Context) ([]Group, error) {
	return s.repo.List(ctx)
}

func (s *service) GetByID(ctx context.Context, id string) (*Group, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NewNotFound("group")
		}
		return nil, err
	}
	return g, nil
}

func (s *service) Update(ctx context.Context, id string, input UpdateInput) (*Group, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NewNotFound("group")
		}
		return nil, err
	}

	if err := validate.Struct(input); err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	g.Name = input.Name
	g.Members = toGroupMembers(input.Members)

	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperr.NewNotFound("group")
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}

func toGroupMembers(userIDs []string) []GroupMember {
	members := make([]GroupMember, len(userIDs))
	for i, uid := range userIDs {
		members[i] = GroupMember{UserID: uid}
	}
	return members
}
