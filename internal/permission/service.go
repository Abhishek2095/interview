package permission

import (
	"context"

	"github.com/go-playground/validator/v10"

	"github.com/Abhishek2095/interview/pkg/logger"
)

var validate = validator.New()

type PermissionService interface {
	Create(ctx context.Context, permission *Permission) error
	GetByID(ctx context.Context, id uint) (*Permission, error)
	GetByIDs(ctx context.Context, ids []uint) ([]Permission, error)
	GetMatchingByIDsAndResource(ctx context.Context, ids []uint, resourceType, resourceID string, accessLevels []AccessLevel) ([]Permission, error)
	Update(ctx context.Context, permission *Permission) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Permission, error)
}

type permissionService struct {
	repo PermissionRepository
	log  logger.Logger
}

func NewPermissionService(repo PermissionRepository, log logger.Logger) PermissionService {
	return &permissionService{repo: repo, log: log}
}

func (s *permissionService) Create(ctx context.Context, permission *Permission) error {
	if err := validate.Struct(permission); err != nil {
		return err
	}
	return s.repo.Create(ctx, permission)
}

func (s *permissionService) GetByID(ctx context.Context, id uint) (*Permission, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *permissionService) GetByIDs(ctx context.Context, ids []uint) ([]Permission, error) {
	return s.repo.GetByIDs(ctx, ids)
}

func (s *permissionService) GetMatchingByIDsAndResource(ctx context.Context, ids []uint, resourceType, resourceID string, accessLevels []AccessLevel) ([]Permission, error) {
	return s.repo.GetMatchingByIDsAndResource(ctx, ids, resourceType, resourceID, accessLevels)
}

func (s *permissionService) Update(ctx context.Context, permission *Permission) error {
	if err := validate.Struct(permission); err != nil {
		return err
	}
	return s.repo.Update(ctx, permission)
}

func (s *permissionService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *permissionService) List(ctx context.Context) ([]Permission, error) {
	return s.repo.List(ctx)
}
