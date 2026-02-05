package expire

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"poc-znak/internal/server/handlers/core"
)

// Handler обработчик для проверки срока годности.
// Поддерживаемые категории: water (waterData.expireDate), milk (milkData.expireDate)
type Handler struct {
	logger *zap.Logger
	resty  *resty.Client
}

// NewHandler создает новый обработчик
func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{
		logger: logger,
		resty:  core.NewUpstreamClient(),
	}
}

// Register регистрирует роуты
func (h *Handler) Register(r fiber.Router) {
	r.Post("/expired", h.expired)
}

// upstreamResponse структура ответа от ЧЗ
type upstreamResponse struct {
	CheckDate int64  `json:"checkDate"`
	Category  string `json:"category"`
	WaterData *struct {
		ExpireDate int64 `json:"expireDate"`
	} `json:"waterData"`
	MilkData *struct {
		ExpireDate int64 `json:"expireDate"`
	} `json:"milkData"`
}

func (h *Handler) expired(c *fiber.Ctx) error {
	start := time.Now()
	endpoint := c.Method() + " " + c.Path()

	// Парсим запрос
	var req ExpireRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Info("expire: invalid json",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusBadRequest),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			zap.Error(err),
		)
		return fiber.NewError(fiber.StatusBadRequest, "INVALID_CODE")
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		h.logger.Info("expire: empty code",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusBadRequest),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
		)
		return fiber.NewError(fiber.StatusBadRequest, "INVALID_CODE")
	}

	// Делаем upstream запрос
	resp, err := h.resty.R().
		SetContext(c.UserContext()).
		SetQueryParam("code", code).
		Get("/mobile/check")

	if err != nil {
		if core.IsTimeout(err) {
			h.logger.Warn("expire: upstream timeout",
				zap.String("endpoint", endpoint),
				zap.Int("http_status", fiber.StatusGatewayTimeout),
				zap.Int64("duration_ms", time.Since(start).Milliseconds()),
				zap.Error(err),
			)
			return fiber.NewError(fiber.StatusGatewayTimeout, "UPSTREAM_TIMEOUT")
		}
		h.logger.Warn("expire: upstream error",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusBadGateway),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			zap.Error(err),
		)
		return fiber.NewError(fiber.StatusBadGateway, "UPSTREAM_ERROR")
	}

	if resp == nil || !resp.IsSuccess() {
		h.logger.Warn("expire: upstream non-success",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusBadGateway),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
		)
		return fiber.NewError(fiber.StatusBadGateway, "UPSTREAM_ERROR")
	}

	// Парсим JSON ответ
	var upResp upstreamResponse
	if err := json.Unmarshal(resp.Body(), &upResp); err != nil {
		h.logger.Error("expire: failed to parse upstream response",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusBadGateway),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			zap.Error(err),
		)
		return fiber.NewError(fiber.StatusBadGateway, "UPSTREAM_ERROR")
	}

	// Проверяем срок годности для поддерживаемых категорий
	result := ExpireResponse{OK: true}

	expireMs := h.getExpireDate(&upResp)
	if expireMs > 0 {
		checkMs := upResp.CheckDate

		// Perplexity: expireDate - это начало даты (00:00:00 UTC).
		// Срок истекает в этот момент, товар годен строго до expireDate.
		secondsLeft := (expireMs - checkMs) / 1000
		if secondsLeft < 0 {
			secondsLeft = 0
		}

		result.Expired = expireMs <= checkMs
		result.ExpireMs = expireMs
		result.CheckMs = checkMs
		result.SecondsLeft = secondsLeft
		result.HasExpiration = true

		h.logger.Info("expire: ok",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusOK),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			zap.String("category", upResp.Category),
			zap.Bool("expired", result.Expired),
		)
	} else {
		// Для неподдерживаемых категорий или отсутствия срока годности
		result.HasExpiration = false
		h.logger.Info("expire: no expiration data",
			zap.String("endpoint", endpoint),
			zap.Int("http_status", fiber.StatusOK),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			zap.String("category", upResp.Category),
		)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// getExpireDate извлекает срок годности из ответа ЧЗ в зависимости от категории
func (h *Handler) getExpireDate(resp *upstreamResponse) int64 {
	switch resp.Category {
	case "water":
		if resp.WaterData != nil && resp.WaterData.ExpireDate > 0 {
			return resp.WaterData.ExpireDate
		}
	case "milk":
		if resp.MilkData != nil && resp.MilkData.ExpireDate > 0 {
			return resp.MilkData.ExpireDate
		}
	}
	// TODO: добавить другие категории (лекарства, и т.д.)
	return 0
}
