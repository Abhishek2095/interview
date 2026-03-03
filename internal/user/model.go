package user

import "github.com/Abhishek2095/interview/internal/platform/model"

type User struct {
	model.BaseModel
	Name     string `gorm:"not null" json:"name" validate:"required"`
	TenantID uint   `gorm:"not null;index" json:"tenant_id" validate:"required"`
}
