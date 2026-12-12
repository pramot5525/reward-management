package http

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/pramot5525/reward-management/pkg/logger"
	"go.uber.org/zap"
)

// ErrorHandler is the Fiber fallback for errors the handlers did not turn
// into a response themselves: framework errors (unknown route, body too
// large, ...) keep their status, anything else, including recovered panics,
// is logged and reported as a generic 500.
func ErrorHandler(c *fiber.Ctx, err error) error {
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(fiber.Map{"error": fiberErr.Message})
	}

	logger.Log.Error("unhandled error",
		zap.String("method", c.Method()), zap.String("path", c.Path()), zap.Error(err))
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
}
