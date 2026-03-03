package rolemap

import (
	"context"

	"gorm.io/gorm"
)

type RoleMapRepository interface {
	Assign(ctx context.Context, rm *RoleMap) error
	Revoke(ctx context.Context, userID, roleID uint) error
	GetByUserID(ctx context.Context, userID uint) ([]RoleMap, error)
	GetByRoleID(ctx context.Context, roleID uint) ([]RoleMap, error)
}

type roleMapRepository struct {
	db *gorm.DB
}

func NewRoleMapRepository(db *gorm.DB) RoleMapRepository {
	return &roleMapRepository{db: db}
}

func (r *roleMapRepository) Assign(ctx context.Context, rm *RoleMap) error {
	return r.db.WithContext(ctx).Create(rm).Error
}

func (r *roleMapRepository) Revoke(ctx context.Context, userID, roleID uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&RoleMap{}).Error
}

func (r *roleMapRepository) GetByUserID(ctx context.Context, userID uint) ([]RoleMap, error) {
	var maps []RoleMap
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&maps).Error; err != nil {
		return nil, err
	}
	return maps, nil
}

func (r *roleMapRepository) GetByRoleID(ctx context.Context, roleID uint) ([]RoleMap, error) {
	var maps []RoleMap
	if err := r.db.WithContext(ctx).Where("role_id = ?", roleID).Find(&maps).Error; err != nil {
		return nil, err
	}
	return maps, nil
}
