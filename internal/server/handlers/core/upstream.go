package core

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	UpstreamBaseURL = "https://mobile.api.crpt.ru"
	UpstreamTimeout = 5 * time.Second
)

// IsTimeout проверяет, является ли ошибка таймаутом
func IsTimeout(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}
	return false
}

// NewUpstreamClient создает resty клиент для upstream
func NewUpstreamClient() *resty.Client {
	return resty.New().
		SetBaseURL(UpstreamBaseURL).
		SetTimeout(UpstreamTimeout)
}
