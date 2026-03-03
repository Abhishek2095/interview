package group

import "github.com/Abhishek2095/interview/internal/platform/model"

type Group struct {
	model.BaseModel
	Name    string        `gorm:"size:100;not null" json:"name" validate:"required,min=2,max=100"`
	Members []GroupMember `gorm:"foreignKey:GroupID" json:"members"`
}

type GroupMember struct {
	model.BaseModel
	GroupID string `gorm:"size:36;not null" json:"group_id"`
	UserID  string `gorm:"size:36;not null" json:"user_id" validate:"required"`
}
