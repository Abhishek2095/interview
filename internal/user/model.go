package user

import "github.com/Abhishek2095/interview/internal/platform/model"

type User struct {
	model.BaseModel
	Name  string `gorm:"size:100;not null" json:"name" validate:"required,min=2,max=100"`
	Email string `gorm:"size:255;not null" json:"email" validate:"required,email"`
}
