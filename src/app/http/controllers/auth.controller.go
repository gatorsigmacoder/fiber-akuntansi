package controllers

import (
	"fmt"
	"log"
	"os"
	"time"

	"crypto/rand"
	"encoding/base64"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/websocketRegistry"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"gopkg.in/gomail.v2"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Username string `json:"username" form:"username" validate:"required"`
	Password string `json:"password" form:"password" validate:"required"`
}

type ForgotEmailRequest struct {
	Email string `json:"email" form:"email" validate:"required"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" form:"token" validate:"required"`
	Password string `json:"password" form:"password" validate:"required"`
}

type RegisterUserRequest struct {
	Name           string `json:"name" form:"name" validate:"required"`
	Username       string `json:"username" form:"username" validate:"required"`
	Email          string `json:"email" form:"email" validate:"required"`
	Password       string `json:"password" form:"password" validate:"required"`
	CompanyName    string `json:"company_name" form:"company_name" validate:"required"`
	CompanyEmail   string `json:"company_email" form:"company_email" validate:"required"`
	CompanyPhone   string `json:"company_phone" form:"company_phone" validate:"required"`
	CompanyAddress string `json:"company_address" form:"company_address" validate:"required"`
}

type testMessage struct {
	ReceiverId string `json:"receiver_id" form:"receiver_id" validate:"required"`
	Message    string `json:"message" form:"message" validate:"required"`
}

func Login(c *fiber.Ctx) error {
	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request body", nil, nil)
	}

	if req.Username == "" || req.Password == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Password or username was not included", nil, nil)
	}

	var user models.User
	// Check by username or email
	result := database.DB.Debug().Preload("Role").Where("username = ? OR email = ?", req.Username, req.Username).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Handle case where user is not found
			return utils.Error(c, fiber.StatusUnauthorized, "Username/email or password is wrong", nil, nil)
		}
		return utils.Error(c, fiber.StatusInternalServerError, "Database error", result.Error.Error(), nil)
	}

	if !utils.CheckPassword(user.Password, req.Password) {
		return utils.Error(c, fiber.StatusUnauthorized, "Username or password is wrong", nil, nil)
	}

	claims := jwt.MapClaims{
		"name":          user.Name,
		"sub":           user.ID,
		"eml":           user.Email,
		"rid":           user.RoleID,
		"rnm":           user.Role.Name,
		"cid":           user.CompanyID,
		"exp":           time.Now().Add(time.Hour * 12).Unix(),
		"token_version": user.TokenVersion,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as response.
	t, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		log.Printf("token.SignedString: %v", err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	data := map[string]string{
		"token": t,
	}

	return utils.Success(c, fiber.StatusOK, "Logged in", data, nil)
}

func Logout(c *fiber.Ctx) error {
	userToken := c.Locals("user")
	token, ok := userToken.(*jwt.Token)
	if !ok {
		return utils.Error(c, fiber.StatusUnauthorized, "Invalid token", nil, nil)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return utils.Error(c, fiber.StatusUnauthorized, "Invalid token", nil, nil)
	}
	userID, ok := claims["sub"].(string)
	if !ok {
		return utils.Error(c, fiber.StatusUnauthorized, "Invalid token claims", nil, nil)
	}
	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return utils.Error(c, fiber.StatusUnauthorized, "User not found", nil, nil)
	}
	user.TokenVersion++
	if err := database.DB.Save(&user).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Could not update token version", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Logged out", nil, nil)
}

func SendForgotPasswordEmail(c *fiber.Ctx) error {
	var req ForgotEmailRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request body", nil, nil)
	}

	if req.Email == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Password or username was not included", nil, nil)
	}

	var user models.User
	result := database.DB.Debug().Where("email = ?", req.Email).First(&user)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Handle case where user is not found
			return utils.Error(c, fiber.StatusUnauthorized, "User unregistered", nil, nil)
		}

		return utils.Error(c, fiber.StatusUnauthorized, "User unregistered", nil, nil)
	}

	token, err := generateRandomToken(32) // 32 bytes = 64 characters in base64
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to generate token", nil, nil)
	}

	data := map[string]interface{}{
		"user_id":    user.ID,
		"token":      token,
		"expires_at": time.Now().Add(2*time.Hour).Unix() * 1000,
		"created_at": time.Now(),
	}

	if result := database.DB.Debug().Model(&models.ResetToken{}).Create(data); result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to create token", result.Error.Error(), nil)
	}

	m := gomail.NewMessage()
	m.SetHeader("From", "teknis@sesasi.id")
	m.SetHeader("To", req.Email)
	m.SetHeader("Subject", "Password reset")
	m.SetBody("text/html", fmt.Sprintf(`<h1>Berikut link untuk mengubah password</h1><p>http://localhost:4000/auth/reset-password?token=%s</p>`, token))

	go func() {
		d := gomail.NewDialer("mail.sesasi.id", 465, "teknis@sesasi.id", "teknis@sesasi")

		if err := d.DialAndSend(m); err != nil {
			panic(err)
		}
	}()

	return utils.Success(c, fiber.StatusOK, "Email sent", nil, nil)
}

func ResetPassword(c *fiber.Ctx) error {
	var request ResetPasswordRequest

	if err := c.BodyParser(&request); err != nil || request.Password == "" || request.Token == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Password and token are required", nil, nil)
	}

	var resetToken models.ResetToken
	result := database.DB.Debug().Where("token = ?", request.Token).First(&resetToken)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Handle case where user is not found
			return utils.Error(c, fiber.StatusUnauthorized, "Token not found", nil, nil)
		}

		return utils.Error(c, fiber.StatusUnauthorized, "Token not found", nil, nil)
	}

	if resetToken.IsUsed {
		return utils.Success(c, fiber.StatusForbidden, "Token has used", nil, nil)
	}

	nowMilli := time.Now().Unix() * 1000

	if nowMilli > resetToken.ExpiresAt {
		return utils.Error(c, fiber.StatusForbidden, "Token expired", map[string]interface{}{
			"expires": resetToken.ExpiresAt,
			"now":     nowMilli,
		}, nil)
	}

	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed parsing password", nil, nil)
	}

	updateData := map[string]any{
		"password": hashedPassword,
	}

	updateUser := database.DB.Debug().Model(&models.User{}).Where("id = ?", resetToken.UserId).Updates(updateData)
	if updateUser.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed updating data", nil, nil)
	}

	if err := database.DB.Debug().Model(&models.ResetToken{}).Where("id = ?", resetToken.ID).Update("is_used", true).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to update token status", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Reset password succeded", nil, nil)
}

func RegisterUser(c *fiber.Ctx) error {
	var request RegisterUserRequest
	if err := c.BodyParser(&request); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Payload can't be null", nil, nil)
	}

	if err := utils.ValidateRequest(c, request); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	var checkEmail models.User
	checkResult := database.DB.Debug().Model(&models.User{}).Where("email = ?", request.Email).First(&checkEmail)
	if checkResult.Error == nil {
		return utils.Error(c, fiber.StatusBadRequest, "Email has been used", nil, nil)
	} else if checkResult.Error != gorm.ErrRecordNotFound {
		return utils.Error(c, fiber.StatusInternalServerError, "Database error", checkResult.Error.Error(), nil)
	}

	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed parsing password", nil, nil)
	}

	var ownerRole models.Role
	findRole := database.DB.Debug().Model(&models.Role{}).Where("name = ?", "Owner").First(&ownerRole)
	if findRole.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Role undefined", nil, nil)
	}

	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback() // Rollback the transaction in case of a panic
		}
	}()

	companyData := map[string]interface{}{
		"name":    request.CompanyName,
		"phone":   request.CompanyPhone,
		"email":   request.CompanyEmail,
		"address": request.CompanyAddress,
	}

	var company models.Company
	if companyResult := tx.Model(&models.Company{}).Create(&companyData).Scan(&company); companyResult.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to add company", companyResult.Error.Error(), nil)
	}

	log.Printf("company : %+v", company)

	userData := map[string]interface{}{
		"name":       request.Name,
		"username":   request.Username,
		"email":      request.Email,
		"password":   hashedPassword,
		"role_id":    ownerRole.ID,
		"company_id": company.ID,
	}

	log.Printf("userData : %+v", userData)

	if userResult := tx.Model(&models.User{}).Create(userData); userResult.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, "User register failed", userResult.Error.Error(), nil)
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to commit transaction", err.Error(), nil)
	}

	return utils.Success(c, fiber.StatusCreated, "User Created", nil, nil)
}

func SetSession(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "session",
		Value:    "abc123",
		Expires:  time.Now().Add(24 * time.Hour),
		Path:     "/",
		Secure:   true,
		HTTPOnly: true,
		SameSite: "None",
	})
	return utils.Success(c, fiber.StatusOK, "Ok", nil, nil)
}

func TestNotification(c *fiber.Ctx) error {
	var request testMessage
	if err := c.BodyParser(&request); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Payload can't be null", nil, nil)
	}

	err := utils.ValidateRequest(c, request)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	websocketRegistry.Registry.BroadcastToUser(request.ReceiverId, []byte(request.Message))
	return utils.Success(c, fiber.StatusOK, "Ok", request, nil)
}

func generateRandomToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
