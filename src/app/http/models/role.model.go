package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Role struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	Name      string         `json:"name" form:"name" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Permission    json.RawMessage        `json:"permission" form:"permission" validate:"gte=2,lte=24" gorm:"type:jsonb;default:null"`
	CreatedAt time.Time      `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:timestamp;"`
}

