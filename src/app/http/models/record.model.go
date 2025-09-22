package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Record struct {
	ID     uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	UserId uuid.UUID `json:"user_id" form:"user_id" validate:"required" gorm:"type:uuid;not null"`
	// AccountId       uuid.UUID  `json:"account_id" form:"account_id" validate:"required" gorm:"type:uuid;not null"`
	Reference         string     `json:"reference" form:"reference" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	TransactionNumber string     `json:"transaction_number" form:"transaction_number" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Type              string     `json:"type" form:"type" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	TagId             uuid.UUID  `json:"tag_id" form:"tag_id" validate:"required" gorm:"type:uuid;not null"`
	Attachment        string     `json:"attachment" form:"attachment" gorm:"type:varchar(128);not null"`
	TransactionDate   *time.Time `json:"transaction_date" form:"transaction_date" validate:"required" gorm:"type:timestamp;"`
	TotalAmount       float64    `json:"total_amount" gorm:"-"`
	CreatedAt         time.Time  `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt         time.Time  `json:"updated_at" gorm:"type:timestamp;"`
	Expenses          []Expense  `json:"expenses" gorm:"foreignKey:RecordId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	// Account Account `json:"account" gorm:"foreignKey:AccountId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
