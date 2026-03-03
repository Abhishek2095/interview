package tenant

import "github.com/Abhishek2095/interview/internal/platform/model"

type Tenant struct {
	model.BaseModel
	Name string `gorm:"not null" json:"name" validate:"required"`
}
