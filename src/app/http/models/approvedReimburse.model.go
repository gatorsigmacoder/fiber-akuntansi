package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type ApprovedReimburse struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	ReimburseId uuid.UUID `json:"reimburse_id" form:"reimburse_id" validate:"required" gorm:"type:uuid;not null"`
	RecordId    uuid.UUID `json:"record_id" form:"record_id" validate:"required" gorm:"type:uuid;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"type:timestamp;"`
}
