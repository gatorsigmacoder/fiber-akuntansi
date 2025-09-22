package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type AccountCategories struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name      string    `json:"name" form:"name" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Value     string    `json:"value" form:"value" validate:"gte=2,lte=4" gorm:"type:varchar(4);not null"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
