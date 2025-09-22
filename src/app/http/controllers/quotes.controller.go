package controllers

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
)

func GetQuoteOfTheDay(c *fiber.Ctx) error {
	var quotes *models.Quotes
	dayPlayed := c.Query("day_played")
	if dayPlayed == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Day played should be included", nil, nil)
	}
	err := database.DB.Model(&models.Quotes{}).Where("day_played = ?", dayPlayed).Find(&quotes).Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", quotes, nil)
}

func GetQuotesPagination(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	perPage := c.QueryInt("per_page", 10)
	offset := (page - 1) * perPage
	author := c.Query("author")
	var totalDatas int64

	var quotes []*models.Quotes
	query := database.DB.Model(&models.Quotes{})
	if author != "" {
		query.Where("author ILIKE ?", "%"+author+"%")
	}
	query.Count(&totalDatas)

	err := query.Limit(perPage).Offset(offset).Find(&quotes).Error

	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}
	data := utils.PaginationResponse(quotes, totalDatas, page, perPage)
	return utils.Success(c, fiber.StatusOK, "Ok", data, nil)
}

func GetQuoteById(c *fiber.Ctx) error {
	var quotes *models.Quotes
	id := c.Params("id")
	if id == "" {
		return utils.Error(c, fiber.StatusBadRequest, "ID should be included", nil, nil)
	}
	err := database.DB.Model(&models.Quotes{}).Where("id = ?", id).Find(&quotes).Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", quotes, nil)
}

func CreateQuote(c *fiber.Ctx) error {
	quote := new(models.Quotes)

	if err := c.BodyParser(quote); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request payload", err.Error(), nil)
	}

	if err := database.DB.Create(&quote).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Quote created", quote, nil)
}

func UpdateQuote(c *fiber.Ctx) error {
	quote := new(models.Quotes)

	if err := c.BodyParser(quote); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request payload", err.Error(), nil)
	}

	id := c.Params("id")

	data := map[string]interface{}{
		"author":     quote.Author,
		"quote":      quote.Quote,
		"day_played": quote.DayPlayed,
	}
	result := database.DB.Debug().Model(&models.Quotes{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to updated quote", result.Error.Error(), nil)
	}
	return utils.Success(c, fiber.StatusCreated, "Success updated quote", data, nil)
}

func DeleteQuote(c *fiber.Ctx) error {
	quote := new(models.Quotes)

	id := c.Params("id")

	result := database.DB.Debug().Where("id = ?", id).Delete(&quote)

	if result.RowsAffected == 0 {
		return utils.Error(c, fiber.StatusNotFound, "Quote not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Delete quote successfully", nil, nil)
}
