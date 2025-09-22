package utils

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func GetUserData(c *fiber.Ctx, key string) (string, error) {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	val, ok := claims[key]
	if !ok {
		return "", fiber.NewError(fiber.StatusUnauthorized, "claim key not found")
	}

	strVal, ok := val.(string)
	if !ok {
		return "", fiber.NewError(fiber.StatusUnauthorized, "claim value is not a string")
	}

	return strVal, nil
}
