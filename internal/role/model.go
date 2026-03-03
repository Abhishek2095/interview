package role

import "github.com/Abhishek2095/interview/internal/platform/model"

type Role struct {
	model.BaseModel
	Name     string `gorm:"not null" json:"name" validate:"required"`
	TenantID uint   `gorm:"not null;index" json:"tenant_id" validate:"required"`
}

// AccessType discriminates whether AccessID refers to a permission or another role.
type AccessType string

const (
	AccessTypePermission AccessType = "permission"
	AccessTypeRole       AccessType = "role"
)

type RoleAccess struct {
	model.BaseModel
	RoleID     uint       `gorm:"not null;index" json:"role_id" validate:"required"`
	AccessID   uint       `gorm:"not null" json:"access_id" validate:"required"`
	AccessType AccessType `gorm:"not null" json:"access_type" validate:"required,oneof=permission role"`
}
