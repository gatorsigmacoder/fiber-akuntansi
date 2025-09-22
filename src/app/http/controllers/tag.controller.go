package controllers

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetTagsPaginated(c *fiber.Ctx) error {
	var tags []*models.Tag
	var totalDatas int64
	page := c.QueryInt("page", 1)
	per_page := c.QueryInt("per_page", 10)
	offset := (page - 1) * per_page

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	database.DB.Model(&models.Tag{}).Count(&totalDatas)

	nameFilter := c.Query("name")
	query := database.DB.Model(&models.Tag{}).
		Joins("JOIN users ON users.id = tags.user_id").
		Where("users.company_id = ?", cid)
	if nameFilter != "" {
		query = query.Where("name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}

	if err := query.Offset(offset).Limit(per_page).Find(&tags).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	data := utils.PaginationResponse(tags, totalDatas, page, per_page)
	return utils.Success(c, fiber.StatusOK, "OK", data, nil)
}

func GetTag(c *fiber.Ctx) error {
	var tags []*models.Tag

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	nameFilter := c.Query("name")
	query := database.DB.Model(&models.Tag{}).
		Joins("JOIN users ON users.id = tags.user_id").
		Where("users.company_id = ?", cid)

	if nameFilter != "" {
		query = query.Where("name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}

	if err := query.Find(&tags).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Something wrong", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "OK", tags, nil)
}

func GetTagById(c *fiber.Ctx) error {
	var tag models.Tag

	id := c.Params("id")
	result := database.DB.Debug().Where("id = ?", id).First(&tag)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Handle case where user is not found
			return utils.Error(c, fiber.StatusNotFound, "Tag not found", nil, nil)
		}

		return utils.Error(c, fiber.StatusBadRequest, "Tag not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", tag, nil)
}

func CreateTag(c *fiber.Ctx) error {
	var tag models.Tag
	if err := c.BodyParser(&tag); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid input", nil, nil)
	}

	if err := database.DB.Create(&tag).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Something wrong", nil, nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Tag created", tag, nil)
}

func UpdateTag(c *fiber.Ctx) error {
	tag := new(models.Tag)

	if err := c.BodyParser(tag); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err.Error())
	}

	id := c.Params("id")

	data := map[string]interface{}{
		"name": tag.Name,
	}
	result := database.DB.Debug().Model(&models.Tag{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to updated tag", result.Error.Error(), nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Success updated tag", data, nil)
}

func DeleteTag(c *fiber.Ctx) error {
	tag := new(models.Tag)

	id := c.Params("id")

	result := database.DB.Debug().Where("id = ?", id).Delete(&tag)

	if result.RowsAffected == 0 {
		return utils.Error(c, fiber.StatusNotFound, "Tag not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Delete tag successfully", nil, nil)
}
