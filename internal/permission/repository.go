package permission

import (
	"context"

	"gorm.io/gorm"
)

type PermissionRepository interface {
	Create(ctx context.Context, permission *Permission) error
	GetByID(ctx context.Context, id uint) (*Permission, error)
	GetByIDs(ctx context.Context, ids []uint) ([]Permission, error)
	GetByTenantID(ctx context.Context, tenantID uint) ([]Permission, error)
	// GetMatchingByIDsAndResource is the authz query path: filters by resource type,
	// resource ID (exact or "*" wildcard), and access level IN the provided list.
	// All filtering is done in the DB — callers receive only the matching rows.
	GetMatchingByIDsAndResource(ctx context.Context, ids []uint, resourceType, resourceID string, accessLevels []AccessLevel) ([]Permission, error)
	Update(ctx context.Context, permission *Permission) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Permission, error)
}

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) Create(ctx context.Context, permission *Permission) error {
	return r.db.WithContext(ctx).Create(permission).Error
}

func (r *permissionRepository) GetByID(ctx context.Context, id uint) (*Permission, error) {
	var p Permission
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *permissionRepository) GetByIDs(ctx context.Context, ids []uint) ([]Permission, error) {
	if len(ids) == 0 {
		return []Permission{}, nil
	}
	var perms []Permission
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

func (r *permissionRepository) GetByTenantID(ctx context.Context, tenantID uint) ([]Permission, error) {
	var perms []Permission
	if err := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

func (r *permissionRepository) GetMatchingByIDsAndResource(ctx context.Context, ids []uint, resourceType, resourceID string, accessLevels []AccessLevel) ([]Permission, error) {
	if len(ids) == 0 {
		return []Permission{}, nil
	}
	var perms []Permission
	err := r.db.WithContext(ctx).
		Where(
			"id IN ? AND resource_type = ? AND (resource_id = ? OR resource_id = '*') AND access_level IN ?",
			ids, resourceType, resourceID, accessLevels,
		).
		Find(&perms).Error
	return perms, err
}

func (r *permissionRepository) Update(ctx context.Context, permission *Permission) error {
	return r.db.WithContext(ctx).Save(permission).Error
}

func (r *permissionRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&Permission{}, id).Error
}

func (r *permissionRepository) List(ctx context.Context) ([]Permission, error) {
	var perms []Permission
	if err := r.db.WithContext(ctx).Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}
