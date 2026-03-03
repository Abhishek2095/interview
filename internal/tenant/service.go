package tenant

import (
	"context"

	"github.com/Abhishek2095/interview/pkg/logger"
	"github.com/go-playground/validator/v10"
)

type TenantService interface {
	Create(ctx context.Context, tenant *Tenant) error
	GetByID(ctx context.Context, id uint) (*Tenant, error)
	Update(ctx context.Context, tenant *Tenant) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Tenant, error)
}

var validate = validator.New()

type tenantService struct {
	repo TenantRepository
	log  logger.Logger
}

func NewTenantService(repo TenantRepository, log logger.Logger) TenantService {
	return &tenantService{repo: repo, log: log}
}

func (s *tenantService) Create(ctx context.Context, tenant *Tenant) error {
	if err := validate.Struct(tenant); err != nil {
		return err
	}
	return s.repo.Create(ctx, tenant)
}

func (s *tenantService) GetByID(ctx context.Context, id uint) (*Tenant, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *tenantService) Update(ctx context.Context, tenant *Tenant) error {
	if err := validate.Struct(tenant); err != nil {
		return err
	}
	return s.repo.Update(ctx, tenant)
}

func (s *tenantService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *tenantService) List(ctx context.Context) ([]Tenant, error) {
	return s.repo.List(ctx)
}
