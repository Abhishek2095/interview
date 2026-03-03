package role

import (
	"context"

	"gorm.io/gorm"
)

type RoleRepository interface {
	Create(ctx context.Context, role *Role) error
	GetByID(ctx context.Context, id uint) (*Role, error)
	GetByTenantID(ctx context.Context, tenantID uint) ([]Role, error)
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Role, error)

	AddAccess(ctx context.Context, access *RoleAccess) error
	RemoveAccess(ctx context.Context, roleID, accessID uint, accessType AccessType) error
	GetAccess(ctx context.Context, roleID uint) ([]RoleAccess, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *roleRepository) GetByID(ctx context.Context, id uint) (*Role, error) {
	var role Role
	if err := r.db.WithContext(ctx).First(&role, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, err
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByTenantID(ctx context.Context, tenantID uint) ([]Role, error) {
	var roles []Role
	if err := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) Update(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *roleRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&Role{}, id).Error
}

func (r *roleRepository) List(ctx context.Context) ([]Role, error) {
	var roles []Role
	if err := r.db.WithContext(ctx).Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) AddAccess(ctx context.Context, a *RoleAccess) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *roleRepository) RemoveAccess(ctx context.Context, roleID, accessID uint, accessType AccessType) error {
	return r.db.WithContext(ctx).
		Where("role_id = ? AND access_id = ? AND access_type = ?", roleID, accessID, accessType).
		Delete(&RoleAccess{}).Error
}

func (r *roleRepository) GetAccess(ctx context.Context, roleID uint) ([]RoleAccess, error) {
	var accesses []RoleAccess
	if err := r.db.WithContext(ctx).Where("role_id = ?", roleID).Find(&accesses).Error; err != nil {
		return nil, err
	}
	return accesses, nil
}
