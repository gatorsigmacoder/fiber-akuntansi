package dtos

import (
	"time"

	"github.com/google/uuid"
)

type ExpenseRequest struct {
	AccountId   uuid.UUID `json:"account_id" form:"account_id" validate:"required,uuid"`
	Description string    `json:"description" form:"description" validate:"required"`
	Debit       float64   `json:"debit" form:"debit" validate:"required"`
	Kredit      float64   `json:"kredit" form:"kredit" validate:"required"`
	IsSaldoAwal string    `json:"is_saldo_awal" form:"is_saldo_awal" validate:"required"`
}

type InputRecordRequest struct {
	UserId            uuid.UUID  `json:"user_id" form:"user_id" validate:"required,uuid"`
	Reference         string     `json:"reference" form:"reference" validate:"gte=2,lte=128"`
	TransactionNumber string     `json:"transaction_number" form:"transaction_number" validate:"gte=2,lte=128"`
	Type              string     `json:"type" form:"type" validate:"required,oneof=income expense"`
	TagId             uuid.UUID  `json:"tag_id" form:"tag_id" validate:"required,uuid"`
	Attachment        string     `json:"attachment" form:"attachment"`
	TransactionDate   *time.Time `json:"transaction_date" form:"transaction_date" validate:"required"`
	// Expenses        []ExpenseRequest `json:"expenses" form:"expenses" validate:"required"`
}
