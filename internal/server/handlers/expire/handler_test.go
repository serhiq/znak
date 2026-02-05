package expire

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/go-core-fx/fiberfx"
	"github.com/go-resty/resty/v2"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func newTestApp(t *testing.T, restyClient *resty.Client) *fiber.App {
	t.Helper()

	app := fiber.New(fiber.Config{ErrorHandler: fiberfx.NewJSONErrorHandler(zap.NewNop())})
	h := &Handler{logger: zap.NewNop(), resty: restyClient}
	h.Register(app.Group("/api/v1/marking"))
	return app
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestExpired_WaterWithExpireDate(t *testing.T) {
	upstreamResp := map[string]any{
		"checkDate": 1770262922750,
		"category":  "water",
		"waterData": map[string]any{
			"expireDate": 1786147200000,
		},
	}
	upstreamBody, _ := json.Marshal(upstreamResp)

	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				Header:        http.Header{"Content-Type": []string{"application/json"}},
				Body:          io.NopCloser(bytes.NewReader(upstreamBody)),
				ContentLength: int64(len(upstreamBody)),
				Request:       r,
			}, nil
		}))

	app := newTestApp(t, restyClient)

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{"code":"0104607"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	var result ExpireResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if !result.OK {
		t.Errorf("ok = false, want true")
	}
	if result.Expired {
		t.Errorf("expired = true, want false")
	}
	if !result.HasExpiration {
		t.Errorf("has_expiration = false, want true")
	}
	if result.SecondsLeft <= 0 {
		t.Errorf("seconds_left = %d, want > 0", result.SecondsLeft)
	}
}

func TestExpired_WaterExpired(t *testing.T) {
	upstreamResp := map[string]any{
		"checkDate": 1786147200000,
		"category":  "water",
		"waterData": map[string]any{
			"expireDate": 1770262922750,
		},
	}
	upstreamBody, _ := json.Marshal(upstreamResp)

	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				Header:        http.Header{"Content-Type": []string{"application/json"}},
				Body:          io.NopCloser(bytes.NewReader(upstreamBody)),
				ContentLength: int64(len(upstreamBody)),
				Request:       r,
			}, nil
		}))

	app := newTestApp(t, restyClient)

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{"code":"0104607"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	var result ExpireResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if !result.OK {
		t.Errorf("ok = false, want true")
	}
	if !result.Expired {
		t.Errorf("expired = false, want true")
	}
	if result.SecondsLeft != 0 {
		t.Errorf("seconds_left = %d, want 0", result.SecondsLeft)
	}
}

func TestExpired_MilkWithExpireDate(t *testing.T) {
	// Ответ от ЧЗ для молока со сроком годности
	upstreamResp := map[string]any{
		"checkDate": 1770277407433,
		"category":  "milk",
		"milkData": map[string]any{
			"expireDate": 1782259200000, // 24 июня 2026
		},
	}
	upstreamBody, _ := json.Marshal(upstreamResp)

	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				Header:        http.Header{"Content-Type": []string{"application/json"}},
				Body:          io.NopCloser(bytes.NewReader(upstreamBody)),
				ContentLength: int64(len(upstreamBody)),
				Request:       r,
			}, nil
		}))

	app := newTestApp(t, restyClient)

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{"code":"0104607"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	var result ExpireResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if !result.OK {
		t.Errorf("ok = false, want true")
	}
	if result.Expired {
		t.Errorf("expired = true, want false")
	}
	if !result.HasExpiration {
		t.Errorf("has_expiration = false, want true")
	}
	if result.ExpireMs != 1782259200000 {
		t.Errorf("expire_ms = %d, want 1782259200000", result.ExpireMs)
	}
}

func TestExpired_NotSupportedCategory(t *testing.T) {
	// Категория без поддержки (например, лекарства)
	upstreamResp := map[string]any{
		"checkDate": 1770262922750,
		"category":  "pharma",
	}
	upstreamBody, _ := json.Marshal(upstreamResp)

	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				Header:        http.Header{"Content-Type": []string{"application/json"}},
				Body:          io.NopCloser(bytes.NewReader(upstreamBody)),
				ContentLength: int64(len(upstreamBody)),
				Request:       r,
			}, nil
		}))

	app := newTestApp(t, restyClient)

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{"code":"0104607"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	var result ExpireResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if !result.OK {
		t.Errorf("ok = false, want true")
	}
	if result.HasExpiration {
		t.Errorf("has_expiration = true, want false")
	}
}

func TestExpired_InvalidCode_400(t *testing.T) {
	app := newTestApp(t, resty.New().SetBaseURL("http://example.invalid"))

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusBadRequest)
	}
}

func TestExpired_UpstreamTimeout_504(t *testing.T) {
	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			r.Context()
			return nil, context.DeadlineExceeded
		}))

	app := newTestApp(t, restyClient)

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{"code":"x"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusGatewayTimeout)
	}
}

func TestExpired_UpstreamError_502(t *testing.T) {
	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(bytes.NewBufferString(`{"error":"fail"}`)),
				Request:    r,
			}, nil
		}))

	app := newTestApp(t, restyClient)

	req, _ := http.NewRequest("POST", "/api/v1/marking/expired", bytes.NewBufferString(`{"code":"x"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusBadGateway)
	}
}
