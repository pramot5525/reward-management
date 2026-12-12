package handler

import (
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/middleware"
	"github.com/pramot5525/reward-management/pkg/errs"
	"github.com/pramot5525/reward-management/pkg/logger"
	"go.uber.org/zap"
)

const dateLayout = "2006-01-02"

var validate = validator.New()

// respondError maps application errors to their HTTP status. Anything else is
// logged and reported as a generic 500 so internal details never reach clients.
func respondError(c *fiber.Ctx, err error) error {
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.Status).JSON(fiber.Map{"error": appErr.Message, "code": appErr.Code})
	}

	logger.Log.Error("request failed",
		zap.String("method", c.Method()), zap.String("path", c.Path()), zap.Error(err))
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
}

func badRequest(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": message})
}

// parseBody decodes and validates the request body into dst. When it returns
// false the 400 response has already been written.
func parseBody(c *fiber.Ctx, dst any) (bool, error) {
	if err := c.BodyParser(dst); err != nil {
		return false, badRequest(c, "invalid request body")
	}
	if err := validate.Struct(dst); err != nil {
		return false, badRequest(c, err.Error())
	}
	return true, nil
}

func parseID(value string) (uint, bool) {
	id, err := strconv.ParseUint(value, 10, 32)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func userID(c *fiber.Ctx) string {
	id, _ := c.Locals(middleware.UserIDKey).(string)
	return id
}
