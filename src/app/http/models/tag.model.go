package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Tag struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	UserId    uuid.UUID		 `json:"user_id" form:"user_id" validate:"required" gorm:"type:uuid;not null"`
	Name        string       `json:"name" form:"name" validate:"gte=2,lte=32" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:timestamp;"`
}