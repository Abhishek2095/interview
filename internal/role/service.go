package role

import (
	"context"

	"github.com/Abhishek2095/interview/pkg/logger"
	"github.com/go-playground/validator/v10"
)

type RoleService interface {
	Create(ctx context.Context, role *Role) error
	GetByID(ctx context.Context, id uint) (*Role, error)
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Role, error)

	AddAccess(ctx context.Context, access *RoleAccess) error
	RemoveAccess(ctx context.Context, roleID, accessID uint, accessType AccessType) error
	GetAccess(ctx context.Context, roleID uint) ([]RoleAccess, error)
}

var validate = validator.New()

type roleService struct {
	repo RoleRepository
	log  logger.Logger
}

func NewRoleService(repo RoleRepository, log logger.Logger) RoleService {
	return &roleService{repo: repo, log: log}
}

func (s *roleService) Create(ctx context.Context, role *Role) error {
	if err := validate.Struct(role); err != nil {
		return err
	}
	return s.repo.Create(ctx, role)
}

func (s *roleService) GetByID(ctx context.Context, id uint) (*Role, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *roleService) Update(ctx context.Context, role *Role) error {
	if err := validate.Struct(role); err != nil {
		return err
	}
	return s.repo.Update(ctx, role)
}

func (s *roleService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *roleService) List(ctx context.Context) ([]Role, error) {
	return s.repo.List(ctx)
}

func (s *roleService) AddAccess(ctx context.Context, access *RoleAccess) error {
	if err := validate.Struct(access); err != nil {
		return err
	}
	return s.repo.AddAccess(ctx, access)
}

func (s *roleService) RemoveAccess(ctx context.Context, roleID, accessID uint, accessType AccessType) error {
	return s.repo.RemoveAccess(ctx, roleID, accessID, accessType)
}

func (s *roleService) GetAccess(ctx context.Context, roleID uint) ([]RoleAccess, error) {
	return s.repo.GetAccess(ctx, roleID)
}
