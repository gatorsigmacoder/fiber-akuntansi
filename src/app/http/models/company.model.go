package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Company struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	Name         string    `json:"name" form:"name" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Phone        string    `json:"phone" form:"phone" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Address      string    `json:"address" form:"address" validate:"gte=2,lte=32" gorm:"not null"`
	Email        string    `json:"email" form:"email" validate:"required,email" gorm:"type:varchar(128);not null"`
	CompanyImage string    `json:"company_image" form:"company_image" gorm:"type:text;"`
	CreatedAt    time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
