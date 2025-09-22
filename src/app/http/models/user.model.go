package models

import (
	"time"

	"github.com/google/uuid"
	_ "gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"` // UUID as primary key
	Name         string    `json:"name" form:"name" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null"`
	Username     string    `json:"username" form:"username" validate:"gte=2,lte=128" gorm:"type:varchar(128);not null;unique"`
	Email        string    `json:"email" form:"email" validate:"required,email" gorm:"type:varchar(128);not null;unique"`
	Password     string    `json:"-" form:"password" validate:"required,gte=8" gorm:"type:varchar(64);not null,colum:password"`
	RoleID       uuid.UUID `json:"role_id" form:"role_id" validate:"required" gorm:"type:uuid;not null"`
	CompanyID    uuid.UUID `json:"company_id" form:"company_id" validate:"required" gorm:"type:uuid;not null"`
	TokenVersion int       `json:"token_version" form:"token_version" gorm:"default:1"`
	ProfileImage string    `json:"profile_image" form:"profile_image" gorm:"type:text;"`
	CreatedAt    time.Time `json:"created_at" gorm:"type:timestamp;"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"type:timestamp;"`
	Role         Role      `json:"role" gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
