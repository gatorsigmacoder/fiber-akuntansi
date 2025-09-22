package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type ResetToken struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	UserId    uuid.UUID `json:"user_id" form:"user_id" validate:"required" gorm:"type:uuid;not null"`
	Token     string    `json:"token" form:"token" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	IsUsed    bool      `json:"is_used" form:"is_used" gorm:"not null;default:false"`
	ExpiresAt int64     `json:"expires_at" gorm:"type:bigint"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
