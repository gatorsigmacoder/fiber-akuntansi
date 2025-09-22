package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type ReimburseStatus string

const (
	ReimbursePending  ReimburseStatus = "pending"
	ReimburseApproved ReimburseStatus = "approved"
	ReimburseRejected ReimburseStatus = "rejected"
)

type Reimburse struct {
	ID              uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	UserId          uuid.UUID       `json:"user_id" form:"user_id" validate:"required" gorm:"type:uuid;not null"`
	Subject         string          `json:"subject" form:"subject" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Attachment      string          `json:"attachment" form:"attachment" gorm:"type:varchar(128);not null"`
	TransactionDate *time.Time      `json:"transaction_date" form:"transaction_date" validate:"required" gorm:"type:timestamp;"`
	Amount          float64         `json:"amount" form:"amount" validate:"required" gorm:"type:double precision;not null;"`
	Status          ReimburseStatus `json:"status" form:"status" validate:"required" gorm:"type:varchar(32);not null;default:'pending'"`
	CreatedAt       time.Time       `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt       time.Time       `json:"updated_at" gorm:"type:timestamp;"`

	// User User `json:"user" gorm:"foreignKey:UserId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
