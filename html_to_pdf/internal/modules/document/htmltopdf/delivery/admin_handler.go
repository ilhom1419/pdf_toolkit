package delivery

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"document-service/internal/core/errors"
	"document-service/internal/modules/document/htmltopdf/domain"
	"document-service/internal/modules/document/htmltopdf/usecase"
)

type AdminApiKeyHandler struct {
	uc *usecase.AdminApiKeyUseCase
}

func NewAdminApiKeyHandler(uc *usecase.AdminApiKeyUseCase) *AdminApiKeyHandler {
	return &AdminApiKeyHandler{
		uc: uc,
	}
}

func (h *AdminApiKeyHandler) RegisterRoutes(app *fiber.App, adminAuthMiddleware fiber.Handler) {
	admin := app.Group("/admin/api-keys", adminAuthMiddleware)
	admin.Post("/", h.CreateKey)
	admin.Get("/", h.ListKeys)
	admin.Patch("/:id", h.UpdateKey)
	admin.Delete("/:id", h.DeleteKey)
}

type CreateKeyRequest struct {
	Name          string `json:"name"`
	Tier          string `json:"tier"`
	Scopes        string `json:"scopes"`
	ExpiresInDays int    `json:"expires_in_days"`
}

func (h *AdminApiKeyHandler) CreateKey(c *fiber.Ctx) error {
	var req CreateKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/bad-request", "Bad Request", "Invalid request body")
	}

	if req.Name == "" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/validation-error", "Validation Error", "Name is required")
	}

	if req.Tier != "free" && req.Tier != "pro" && req.Tier != "enterprise" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/validation-error", "Validation Error", "Invalid tier (must be free, pro, or enterprise)")
	}

	if req.ExpiresInDays <= 0 {
		req.ExpiresInDays = 30 // default 30 days
	}

	if req.Scopes == "" {
		req.Scopes = "render"
	}

	rawKey, key, err := h.uc.CreateKey(c.UserContext(), req.Name, req.Tier, req.Scopes, req.ExpiresInDays)
	if err != nil {
		return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", err.Error())
	}

	type CreateKeyResponse struct {
		*domain.ApiKey
		RawKey string `json:"api_key"`
	}

	return c.Status(fiber.StatusCreated).JSON(CreateKeyResponse{
		ApiKey: key,
		RawKey: rawKey,
	})
}

func (h *AdminApiKeyHandler) ListKeys(c *fiber.Ctx) error {
	keys, err := h.uc.ListKeys(c.UserContext())
	if err != nil {
		return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", err.Error())
	}

	return c.JSON(keys)
}

type UpdateKeyRequest struct {
	Tier      string    `json:"tier"`
	Status    string    `json:"status"`
	Scopes    string    `json:"scopes"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (h *AdminApiKeyHandler) UpdateKey(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/validation-error", "Validation Error", "ID param is required")
	}

	var req UpdateKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/bad-request", "Bad Request", "Invalid request body")
	}

	if req.Tier != "" && req.Tier != "free" && req.Tier != "pro" && req.Tier != "enterprise" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/validation-error", "Validation Error", "Invalid tier")
	}

	if req.Status != "" && req.Status != "active" && req.Status != "revoked" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/validation-error", "Validation Error", "Invalid status")
	}

	err := h.uc.UpdateKey(c.UserContext(), id, req.Tier, req.Status, req.Scopes, req.ExpiresAt)
	if err != nil {
		return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AdminApiKeyHandler) DeleteKey(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/validation-error", "Validation Error", "ID param is required")
	}

	err := h.uc.DeleteKey(c.UserContext(), id)
	if err != nil {
		return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}
