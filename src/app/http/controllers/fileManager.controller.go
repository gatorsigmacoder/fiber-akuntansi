package controllers

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
)

func OpenFile(c *fiber.Ctx) error {
	fileName := c.Query("file_name")
	fileType := c.Query("type")

	if fileName == "" {
		return utils.Error(c, fiber.StatusBadRequest, "File name cannot be null", nil, nil)
	}

	if fileType == "" {
		return utils.Error(c, fiber.StatusBadRequest, "File type cannot be null", nil, nil)
	}

	var filePath string
	if fileType == "records" {
		filePath = "./storage/uploads/records/" + fileName
	} else if fileType == "reimburse" {
		filePath = "./storage/uploads/reimburse/" + fileName
	}

	return c.SendFile(filePath, true)
}
