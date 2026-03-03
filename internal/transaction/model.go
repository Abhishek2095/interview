package transaction

import "github.com/Abhishek2095/interview/internal/platform/model"

type SplitWay string

const (
	SplitEqual      SplitWay = "equal"
	SplitSpecific   SplitWay = "specific"
	SplitPercentage SplitWay = "percentage"
)

type SplitType string

const (
	Credit SplitType = "credit"
	Debit  SplitType = "debit"
)

type Transaction struct {
	model.BaseModel
	GroupID  string   `gorm:"size:36;not null" json:"group_id" validate:"required"`
	UserID   string   `gorm:"size:36;not null" json:"user_id" validate:"required"`
	Amount   int64    `gorm:"not null" json:"amount" validate:"required,gt=0"`
	SplitWay SplitWay `gorm:"size:20;not null" json:"split_way" validate:"required,oneof=equal specific percentage"`
	Splits   []Split  `gorm:"foreignKey:TransactionID" json:"splits"`
}

type Split struct {
	model.BaseModel
	TransactionID string    `gorm:"size:36;not null" json:"transaction_id"`
	UserID        string    `gorm:"size:36;not null" json:"user_id" validate:"required"`
	Amount        int64     `gorm:"not null" json:"amount" validate:"required"`
	Type          SplitType `gorm:"size:10;not null" json:"type" validate:"required,oneof=credit debit"`
}
