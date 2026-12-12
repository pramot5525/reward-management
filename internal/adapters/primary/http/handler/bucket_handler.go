package handler

import (
	"io"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/pramot5525/reward-management/internal/core/ports/input"
)

// imageExtensions lists the accepted upload types, keyed by sniffed content type.
var imageExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

type BucketHandler struct {
	usecase input.BucketUsecase
}

func NewBucketHandler(usecase input.BucketUsecase) *BucketHandler {
	return &BucketHandler{usecase: usecase}
}

func (h *BucketHandler) UploadImage(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return badRequest(c, "file is required")
	}

	f, err := file.Open()
	if err != nil {
		return respondError(c, err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return respondError(c, err)
	}

	// Trust the bytes, not the client: the type is sniffed from the content
	// and the object key is generated, so uploads cannot overwrite each other
	// or smuggle a path or a non-image file into the public bucket.
	contentType := http.DetectContentType(data)
	ext, ok := imageExtensions[contentType]
	if !ok {
		return badRequest(c, "file must be a JPEG, PNG, GIF or WebP image")
	}

	key := "uploads/" + uuid.NewString() + ext
	url, err := h.usecase.UploadImage(key, data, contentType)
	if err != nil {
		return respondError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"url": url})
}

func (h *BucketHandler) Ping(c *fiber.Ctx) error {
	if err := h.usecase.PingStorage(); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "down"})
	}
	return c.JSON(fiber.Map{"status": "up"})
}
