package user

import "github.com/Abhishek2095/interview/internal/platform/model"

// User represents an application user.
type User struct {
	model.BaseModel
	Name  string `gorm:"size:100;not null" json:"name"  validate:"required,min=2,max=100"`
	Email string `gorm:"size:255;not null" json:"email" validate:"required,email"`
	Age   uint   `gorm:"not null"          json:"age"   validate:"required,gte=18,lte=130"`
}
