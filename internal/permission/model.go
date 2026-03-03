package permission

import "github.com/Abhishek2095/interview/internal/platform/model"

type AccessLevel string

const (
	AccessLevelAdmin AccessLevel = "admin"
	AccessLevelWrite AccessLevel = "write"
	AccessLevelRead  AccessLevel = "read"
)

type Permission struct {
	model.BaseModel
	Name         string      `gorm:"not null" json:"name" validate:"required"`
	TenantID     uint        `gorm:"not null;index" json:"tenant_id" validate:"required"`
	ResourceType string      `gorm:"not null" json:"resource_type" validate:"required"`
	ResourceID   string      `gorm:"not null" json:"resource_id" validate:"required"`
	AccessLevel  AccessLevel `gorm:"not null" json:"access_level" validate:"required,oneof=admin write read"`
}
