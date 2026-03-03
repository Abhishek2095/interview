package rolemap

import (
	"context"

	"github.com/Abhishek2095/interview/pkg/logger"
	"github.com/go-playground/validator/v10"
)

type RoleMapService interface {
	Assign(ctx context.Context, rm *RoleMap) error
	Revoke(ctx context.Context, userID, roleID uint) error
	GetByUserID(ctx context.Context, userID uint) ([]RoleMap, error)
	GetByRoleID(ctx context.Context, roleID uint) ([]RoleMap, error)
}

var validate = validator.New()

type roleMapService struct {
	repo RoleMapRepository
	log  logger.Logger
}

func NewRoleMapService(repo RoleMapRepository, log logger.Logger) RoleMapService {
	return &roleMapService{repo: repo, log: log}
}

func (s *roleMapService) Assign(ctx context.Context, rm *RoleMap) error {
	if err := validate.Struct(rm); err != nil {
		return err
	}
	return s.repo.Assign(ctx, rm)
}

func (s *roleMapService) Revoke(ctx context.Context, userID, roleID uint) error {
	return s.repo.Revoke(ctx, userID, roleID)
}

func (s *roleMapService) GetByUserID(ctx context.Context, userID uint) ([]RoleMap, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *roleMapService) GetByRoleID(ctx context.Context, roleID uint) ([]RoleMap, error) {
	return s.repo.GetByRoleID(ctx, roleID)
}
