package rolemap

import "github.com/Abhishek2095/interview/internal/platform/model"

type RoleMap struct {
	model.BaseModel
	UserID uint `gorm:"not null;index" json:"user_id" validate:"required"`
	RoleID uint `gorm:"not null;index" json:"role_id" validate:"required"`
}
