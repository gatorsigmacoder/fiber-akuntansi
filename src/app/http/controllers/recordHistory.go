package controllers

import (
	"time"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type HistoryWithUser struct {
	Id        uuid.UUID `json:"id"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func GetRecordUpdateHistory(c *fiber.Ctx) error {
	recordId := c.Params("id")

	var history []HistoryWithUser

	err := database.DB.Table("record_update_histories as h").
		Select("h.id, users.name AS user_name, h.created_at, h.updated_at").
		Joins("LEFT JOIN users ON users.id = h.user_id").
		Where("h.record_id = ?", recordId).
		Order("h.created_at DESC").
		Scan(&history).Error

	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", history, nil)
}
