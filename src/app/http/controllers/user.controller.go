package controllers

import (
	"encoding/base64"
	"io"
	"strings"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type CreateUserRequest struct {
	Username  string `json:"username" form:"username" validate:"required"`
	Name      string `json:"name" form:"name" validate:"required"`
	Email     string `json:"email" form:"email" validate:"required"`
	Password  string `json:"password" form:"password" validate:"required"`
	CompanyId string `json:"company_id" form:"company_id" validate:"required"`
	RoleId    string `json:"role_id" form:"role_id" validate:"required"`
}

func GetAllUsers(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	perPage := c.QueryInt("per_page", 10)
	offset := (page - 1) * perPage
	companyId := c.Query("company_id")
	except := c.Query("except", "")
	exceptParse := strings.Split(except, ",")
	name := c.Query("name")

	var users []struct {
		Id       string `json:"id"`
		Name     string `json:"name"`
		Username string `json:"username"`
		Email    string `json:"email"`
		RoleName string `json:"role_name"`
	}
	var total int64

	// Count total users
	query := database.DB.Model(&models.User{}).
		Joins("LEFT JOIN roles ON roles.id = users.role_id")
	if companyId != "" {
		query = query.Where("users.company_id = ?", companyId)
	}

	isEmpty := len(exceptParse) == 0 || (len(exceptParse) == 1 && exceptParse[0] == "")
	if !isEmpty {
		query = query.Where("roles.name NOT IN ?", exceptParse)
	}

	if name != "" {
		query = query.Where("users.name ILIKE ?", "%"+name+"%")
	}
	query.Count(&total)

	// Fetch paginated users
	query.Select("users.id, users.name, users.username, users.email, roles.name AS role_name").
		Limit(perPage).
		Offset(offset).
		Scan(&users)

	// Prepare paginated response
	response := map[string]interface{}{
		"data":       users,
		"total":      total,
		"page":       page,
		"per_page":   perPage,
		"total_page": (total + int64(perPage) - 1) / int64(perPage), // Calculate total pages
	}

	return utils.Success(c, fiber.StatusOK, "Ok", response, nil)
}

func CreateUsers(c *fiber.Ctx) error {
	var createUserRequest CreateUserRequest

	if err := c.BodyParser(&createUserRequest); err != nil {
		return utils.Error(c, fiber.StatusServiceUnavailable, "Service unavailable", err.Error(), nil)
	}

	if err := utils.ValidateRequest(c, createUserRequest); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	hashPassword, err := utils.HashPassword(createUserRequest.Password)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Status internal server error", nil, nil)
	}

	userCreateData := map[string]interface{}{
		"name":       createUserRequest.Name,
		"username":   createUserRequest.Username,
		"email":      createUserRequest.Email,
		"password":   hashPassword,
		"company_id": createUserRequest.CompanyId,
		"role_id":    createUserRequest.RoleId,
	}

	createProc := database.DB.Debug().Model(&models.User{}).Create(userCreateData)
	if createProc.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed creating user", nil, nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Success Created new User", nil, nil)
}

func GetUserById(c *fiber.Ctx) error {
	var user models.User

	id := c.Params("id")
	result := database.DB.Debug().Where("id = ?", id).First(&user)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Handle case where user is not found
			return utils.Error(c, fiber.StatusBadRequest, "User not found", nil, nil)
		}

		return utils.Error(c, fiber.StatusBadRequest, "User not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", user, nil)
}

func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	username := c.FormValue("username")
	name := c.FormValue("name")
	email := c.FormValue("email")
	password := c.FormValue("password")

	// Find the user by ID
	var user models.User
	if err := database.DB.Debug().Where("id = ?", id).First(&user).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	if username == "" && name == "" && email == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Incorrect payload", nil, nil)
	}
	userPass := user.Password
	if password != "" {
		hashedPassword, err := utils.HashPassword(password)
		if err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, "Status internal server error", nil, nil)
		}
		userPass = hashedPassword
	}

	imageBase64 := user.ProfileImage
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
		"name":          name,
		"username":      username,
		"email":         email,
		"password":      userPass,
		"profile_image": imageBase64,
	}

	result := database.DB.Debug().Model(&models.User{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to updated user", result.Error.Error(), nil)
	}
	return utils.Success(c, fiber.StatusCreated, "Success updated user", data, nil)
}

func DeleteUser(c *fiber.Ctx) error {
	user := new(models.User)

	id := c.Params("id")

	result := database.DB.Debug().Where("id = ?", id).Delete(&user)

	if result.RowsAffected == 0 {
		return utils.Error(c, fiber.StatusNotFound, "User not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Delete user successfully", nil, nil)
}

func Restricted(c *fiber.Ctx) error {
	sub, err := utils.GetUserData(c, "sub")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	var onlineUser models.User

	result := database.DB.Debug().Where("id = ?", sub).First(&onlineUser)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return utils.Error(c, fiber.StatusNotFound, "User not found", nil, nil)
		}

		return utils.Error(c, fiber.StatusInternalServerError, "Internal server error", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Authenticated user", nil, nil)
}

func SessionRole(c *fiber.Ctx) error {
	sub, err := utils.GetUserData(c, "sub")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	var onlineUser models.User

	result := database.DB.Preload("Role").Where("id = ?", sub).First(&onlineUser)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return utils.Error(c, fiber.StatusNotFound, "User not found", nil, nil)
		}

		return utils.Error(c, fiber.StatusInternalServerError, "Internal server error", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", onlineUser, nil)
}
