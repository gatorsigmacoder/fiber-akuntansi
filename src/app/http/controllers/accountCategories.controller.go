package controllers

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
)

func GetAccountCategories(c *fiber.Ctx) error {
	var AccountCategories []*models.AccountCategories

	nameFilter := c.Query("name")
	query := database.DB.Model(&models.AccountCategories{})
	if nameFilter != "" {
		query = query.Where("name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}

	if err := query.Find(&AccountCategories).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "OK", AccountCategories, nil)
}
