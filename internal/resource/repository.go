package resource

import (
	"context"

	"gorm.io/gorm"
)

type ResourceRepository interface {
	Create(ctx context.Context, resource *Resource) error
	GetByID(ctx context.Context, id uint) (*Resource, error)
	GetByTenantID(ctx context.Context, tenantID uint) ([]Resource, error)
	Update(ctx context.Context, resource *Resource) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Resource, error)
}

type resourceRepository struct {
	db *gorm.DB
}

func NewResourceRepository(db *gorm.DB) ResourceRepository {
	return &resourceRepository{db: db}
}

func (r *resourceRepository) Create(ctx context.Context, resource *Resource) error {
	return r.db.WithContext(ctx).Create(resource).Error
}

func (r *resourceRepository) GetByID(ctx context.Context, id uint) (*Resource, error) {
	var resource Resource
	if err := r.db.WithContext(ctx).First(&resource, id).Error; err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *resourceRepository) GetByTenantID(ctx context.Context, tenantID uint) ([]Resource, error) {
	var resources []Resource
	if err := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

func (r *resourceRepository) Update(ctx context.Context, resource *Resource) error {
	return r.db.WithContext(ctx).Save(resource).Error
}

func (r *resourceRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&Resource{}, id).Error
}

func (r *resourceRepository) List(ctx context.Context) ([]Resource, error) {
	var resources []Resource
	if err := r.db.WithContext(ctx).Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}
