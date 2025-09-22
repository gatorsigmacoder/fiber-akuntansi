package utils

import (
	"fmt"
	"reflect"

	"github.com/gofiber/fiber/v2"
)

func ValidateRequest(c *fiber.Ctx, request any) error {
	v := reflect.ValueOf(request)
	t := reflect.TypeOf(request)
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldName := t.Field(i).Name
		if field.Kind() == reflect.String && field.String() == "" {
			return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf(`%s is required`, fieldName))
		}
	}
	return nil
}
