package resource

import "github.com/Abhishek2095/interview/internal/platform/model"

type Resource struct {
	model.BaseModel
	TenantID     uint   `gorm:"not null;index" json:"tenant_id" validate:"required"`
	ResourceType string `gorm:"not null" json:"resource_type" validate:"required"`
}
