package controllers

import (
	"encoding/base64"
	"io"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetCompany(c *fiber.Ctx) error {
	var companies []*models.Company
	var totalDatas int64
	page := c.QueryInt("page", 1)
	per_page := c.QueryInt("per_page", 10)
	offset := (page - 1) * per_page
	nameFilter := c.Query("name")

	query := database.DB.Model(&models.Company{})

	if nameFilter != "" {
		query = query.Where("name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}
	query.Count(&totalDatas)

	if err := query.Offset(offset).Limit(per_page).Find(&companies).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	data := utils.PaginationResponse(companies, totalDatas, page, per_page)
	return utils.Success(c, fiber.StatusOK, "OK", data, nil)
}

func GetCompanyById(c *fiber.Ctx) error {
	id := c.Params("id")

	var company models.Company
	result := database.DB.Debug().Where("id = ?", id).First(&company)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return utils.Error(c, fiber.StatusNotFound, "Data tidak ditemukan", nil, nil)
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Internal server error", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", company, nil)
}

func UpdateCompany(c *fiber.Ctx) error {
	company := new(models.Company)

	if err := c.BodyParser(company); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request payload", err.Error(), nil)
	}

	id := c.Params("id")

	imageBase64 := company.CompanyImage
	file, err := c.FormFile("image")
	if err == nil {
		// Open the uploaded file
		fileContent, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open image file"})
		}
		defer fileContent.Close()

		// Read the file content into a byte slice
		imageBytes, err := io.ReadAll(fileContent)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read image file"})
		}

		// Encode the image bytes to a base64 string
		imageBase64 = base64.StdEncoding.EncodeToString(imageBytes)
	}

	data := map[string]interface{}{
		"name":          company.Name,
		"phone":         company.Phone,
		"address":       company.Address,
		"email":         company.Email,
		"company_image": imageBase64,
	}
	result := database.DB.Debug().Model(&models.Company{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to updated company", result.Error.Error(), nil)
	}
	return utils.Success(c, fiber.StatusCreated, "Success updated company", data, nil)
}
