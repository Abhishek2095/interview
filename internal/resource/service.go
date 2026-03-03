package resource

import (
	"context"

	"github.com/go-playground/validator/v10"

	"github.com/Abhishek2095/interview/pkg/logger"
)

var validate = validator.New()

type ResourceService interface {
	Create(ctx context.Context, resource *Resource) error
	GetByID(ctx context.Context, id uint) (*Resource, error)
	Update(ctx context.Context, resource *Resource) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Resource, error)
}

type resourceService struct {
	repo ResourceRepository
	log  logger.Logger
}

func NewResourceService(repo ResourceRepository, log logger.Logger) ResourceService {
	return &resourceService{repo: repo, log: log}
}

func (s *resourceService) Create(ctx context.Context, resource *Resource) error {
	if err := validate.Struct(resource); err != nil {
		s.log.Warn("resource validation failed on create", "error", err)
		return err
	}
	return s.repo.Create(ctx, resource)
}

func (s *resourceService) GetByID(ctx context.Context, id uint) (*Resource, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *resourceService) Update(ctx context.Context, resource *Resource) error {
	if err := validate.Struct(resource); err != nil {
		s.log.Warn("resource validation failed on update", "error", err)
		return err
	}
	return s.repo.Update(ctx, resource)
}

func (s *resourceService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *resourceService) List(ctx context.Context) ([]Resource, error) {
	return s.repo.List(ctx)
}
