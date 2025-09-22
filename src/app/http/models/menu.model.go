package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Menu struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	Name      string         `json:"name" form:"name" validate:"gte=2,lte=16" gorm:"type:varchar(64);not null"`
	Type      string         `json:"type" form:"type" validate:"gte=2,lte=16" gorm:"type:varchar(16);not null"`
	Submenus  *[]byte         `json:"submenus" form:"submenus" validate:"gte=2,lte=24" gorm:"type:jsonb;default:null"`
	CreatedAt time.Time      `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:timestamp;"`
}