package controllers

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
)

func MyNotifications(c *fiber.Ctx) error {
	myId := c.Params("id")
	if myId == "" || myId == ":id" {
		return utils.Error(c, fiber.StatusBadRequest, "Please specify object", nil, nil)
	}

	var notifications []models.Notification
	var unreadNotif int64
	err := database.DB.Model(&models.Notification{}).Where("recipient_id = ?", myId).Order("created_at DESC").Find(&notifications).Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	err = database.DB.Model(&models.Notification{}).Where("recipient_id = ? AND is_read = ?", myId, false).Count(&unreadNotif).Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	metaData := map[string]interface{}{
		"unread_notif": unreadNotif,
	}
	return utils.Success(c, fiber.StatusOK, "Ok", notifications, metaData)
}

func ReadNotification(c *fiber.Ctx) error {
	notifId := c.Params("id")
	if notifId == "" || notifId == ":id" {
		return utils.Error(c, fiber.StatusBadRequest, "Please specify object "+notifId, nil, nil)
	}

	data := map[string]interface{}{
		"is_read": true,
	}
	err := database.DB.Debug().Model(&models.Notification{}).Where("id = ?", notifId).Updates(data).Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Updated", nil, nil)
}
