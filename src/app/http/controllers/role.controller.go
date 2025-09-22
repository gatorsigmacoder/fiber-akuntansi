package controllers

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetRoleById(c *fiber.Ctx) error {
	id := c.Params("id")

	var role models.Role
	result := database.DB.Debug().Where("id = ?", id).First(&role)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return utils.Error(c, fiber.StatusNotFound, "Data tidak ditemukan", nil, nil)
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Internal server error", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", role, nil)
}

func GetListRoles(c *fiber.Ctx) error {
	var roles []*models.Role

	nameFilter := c.Query("name")
	exceptFilter := c.Query("except")
	query := database.DB.Model(&models.Role{})
	if nameFilter != "" {
		query = query.Where("name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}

	if exceptFilter != "" {
		exceptNames := utils.SplitAndTrim(exceptFilter, ",") // Utility function to split and trim
		query = query.Where("name NOT IN ?", exceptNames)
	}

	if err := query.Find(&roles).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Something wrong", err.Error(), nil)
	}

	if len(roles) == 0 {
		return utils.Error(c, fiber.StatusNotFound, "No roles found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "OK", roles, nil)
}
