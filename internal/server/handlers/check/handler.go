package check

import (
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"poc-znak/internal/server/handlers/core"
)

type Handler struct {
	logger *zap.Logger
	resty  *resty.Client
}

func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{
		logger: logger,
		resty:  core.NewUpstreamClient(),
	}
}

func (h *Handler) Register(r fiber.Router) {
	r.Post("/check", h.check)
}

func (h *Handler) check(c *fiber.Ctx) error {
	var req CheckRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "INVALID_CODE")
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		return fiber.NewError(fiber.StatusBadRequest, "INVALID_CODE")
	}

	resp, err := h.resty.R().
		SetContext(c.UserContext()).
		SetQueryParam("code", code).
		Get("/mobile/check")

	if err != nil {
		if core.IsTimeout(err) {
			return fiber.NewError(fiber.StatusGatewayTimeout, "UPSTREAM_TIMEOUT")
		}
		return fiber.NewError(fiber.StatusBadGateway, "UPSTREAM_ERROR")
	}

	if resp == nil || !resp.IsSuccess() {
		return fiber.NewError(fiber.StatusBadGateway, "UPSTREAM_ERROR")
	}

	return c.Status(fiber.StatusOK).Send(resp.Body())
}
