package group

import (
	"context"

	"gorm.io/gorm"
)

// ErrNotFound is returned when a group is not found.
var ErrNotFound = gorm.ErrRecordNotFound

type GroupRepository interface {
	Create(ctx context.Context, group *Group) error
	GetByID(ctx context.Context, id string) (*Group, error)
	List(ctx context.Context) ([]Group, error)
	Update(ctx context.Context, group *Group) error
	Delete(ctx context.Context, id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) GroupRepository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, group *Group) error {
	return r.db.WithContext(ctx).Create(group).Error
}

func (r *repository) GetByID(ctx context.Context, id string) (*Group, error) {
	var g Group
	if err := r.db.WithContext(ctx).Preload("Members").First(&g, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *repository) List(ctx context.Context) ([]Group, error) {
	var groups []Group
	if err := r.db.WithContext(ctx).Preload("Members").Find(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}

func (r *repository) Update(ctx context.Context, group *Group) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", group.ID).Delete(&GroupMember{}).Error; err != nil {
			return err
		}
		return tx.Save(group).Error
	})
}

func (r *repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", id).Delete(&GroupMember{}).Error; err != nil {
			return err
		}
		return tx.Delete(&Group{}, "id = ?", id).Error
	})
}
