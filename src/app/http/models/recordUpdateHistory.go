package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type RecordUpdateHistory struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	RecordId  uuid.UUID `json:"record_id" form:"record_id" validate:"required" gorm:"type:uuid;not null"`
	UserId    uuid.UUID `json:"user_id" form:"user_id" validate:"required" gorm:"type:uuid;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
