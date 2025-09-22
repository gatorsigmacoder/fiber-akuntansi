package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Quotes struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	Author    string    `json:"author" form:"author" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Quote     string    `json:"quote" form:"quote" validate:"required" gorm:"type:text;not null"`
	DayPlayed string    `json:"day_played" form:"day_played" validate:"gte=2,lte=128" gorm:"type:varchar(6);not null"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
