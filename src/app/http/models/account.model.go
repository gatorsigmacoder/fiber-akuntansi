package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type Account struct {
	ID                uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	CompanyID         *uuid.UUID `json:"company_id" form:"company_id" validate:"omitempty" gorm:"type:uuid"`
	AccountCategoryID uuid.UUID  `json:"account_category_id" form:"account_category_id" validate:"required" gorm:"type:uuid;not null"`
	Name              string     `json:"name" form:"name" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	AccountCode       string     `json:"account_code" form:"account_code" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null;unique"`
	IsNative          bool       `json:"is_native" form:"is_native" gorm:"type:boolean;default:false"`
	CreatedAt         time.Time  `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt         time.Time  `json:"updated_at" gorm:"type:timestamp;"`
	// Records []Record `json:"records" gorm:"foreignKey:AccountId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
