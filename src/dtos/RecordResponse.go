package dtos

import (
	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Expense struct {
	AccountId   uuid.UUID `json:"account_id"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Identifier  string    `json:"identifier"`
}

type Record struct {
	ID              uuid.UUID `gorm:"primaryKey" json:"id"`
	UserId          uuid.UUID `json:"user_id"`
	Reference       string    `json:"reference"`
	Type            string    `json:"type"`
	Tag             string    `json:"tag"`
	Attachment      string    `json:"attachment"`
	TransactionDate string    `json:"transaction_date"`
	Expenses        []Expense `gorm:"foreignKey:RecordId" json:"expenses"`
	TotalAmount     float64   `gorm:"-" json:"total_amount"` // Add TotalAmount field (ignored by GORM)
}
