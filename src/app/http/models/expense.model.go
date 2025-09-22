package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Expense struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	RecordId    uuid.UUID `json:"record_id" form:"record_id" validate:"required" gorm:"type:uuid;not null"`
	AccountId   uuid.UUID `json:"account_id" form:"account_id" validate:"required" gorm:"type:uuid;not null"`
	Description string    `json:"description" form:"description" validate:"required" gorm:"type:text;not null"`
	Debit       float64   `json:"debit" form:"debit" validate:"required" gorm:"type:double precision;not null"`
	Kredit      float64   `json:"kredit" form:"kredit" validate:"required" gorm:"type:double precision;not null"`
	IsSaldoAwal string    `json:"is_saldo_awal" form:"is_saldo_awal" validate:"required" gorm:"type:text;not null;default:0;index"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
