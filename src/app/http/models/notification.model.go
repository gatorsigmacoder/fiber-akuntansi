package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID          uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	SenderId    uuid.UUID       `json:"sender_id" form:"sender_id" validate:"required" gorm:"type:uuid;not null"`
	RecipientId uuid.UUID       `json:"recipient_id" form:"senderecipient_idr_id" validate:"required" gorm:"type:uuid;not null"`
	Type        string          `json:"type" form:"type" gorm:"type:varchar(128);not null"`
	EntityId    uuid.UUID       `json:"entity_id" form:"entity_id" validate:"required" gorm:"type:uuid;not null"`
	Payload     json.RawMessage `json:"payload" form:"payload" validate:"gte=2,lte=24" gorm:"type:jsonb;default:null"`
	IsRead      bool            `json:"is_read" form:"is_read" gorm:"not null;default:false"`
	CreatedAt   time.Time       `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt   time.Time       `json:"updated_at" gorm:"type:timestamp;"`
}
