package check

import (
	"bytes"
	"context"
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

func TestCheck_PassthroughBytes(t *testing.T) {
	want := []byte("{\"b\":2, \"a\":1}\n")

	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				Header:        http.Header{"Content-Type": []string{"application/json"}},
				Body:          io.NopCloser(bytes.NewReader(want)),
				ContentLength: int64(len(want)),
				Request:       r,
			}, nil
		}))
	app := newTestApp(t, restyClient)

	req, err := http.NewRequest("POST", "/api/v1/marking/check", bytes.NewBufferString(`{"code":"0104607"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })

	got, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("body mismatch: got %q want %q", got, want)
	}
}

func TestCheck_InvalidCode_400(t *testing.T) {
	app := newTestApp(t, resty.New().SetBaseURL("http://example.invalid"))

	req, err := http.NewRequest("POST", "/api/v1/marking/check", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })

	got, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusBadRequest)
	}
	if !bytes.Equal(got, []byte(`{"message":"INVALID_CODE","code":400}`)) {
		t.Fatalf("body = %q, want %q", got, `{"message":"INVALID_CODE","code":400}`)
	}
}

func TestCheck_UpstreamNon2xx_502(t *testing.T) {
	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body := []byte(`{"error":"nope"}`)
			return &http.Response{
				StatusCode:    http.StatusInternalServerError,
				Body:          io.NopCloser(bytes.NewReader(body)),
				ContentLength: int64(len(body)),
				Request:       r,
			}, nil
		}))
	app := newTestApp(t, restyClient)

	req, err := http.NewRequest("POST", "/api/v1/marking/check", bytes.NewBufferString(`{"code":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })

	got, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusBadGateway)
	}
	if !bytes.Equal(got, []byte(`{"message":"Bad Gateway","code":502}`)) {
		t.Fatalf("body = %q, want %q", got, `{"message":"Bad Gateway","code":502}`)
	}
}

func TestCheck_UpstreamTimeout_504(t *testing.T) {
	restyClient := resty.New().
		SetBaseURL("http://upstream.test").
		SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			r.Context()
			return nil, context.DeadlineExceeded
		}))

	app := newTestApp(t, restyClient)

	req, err := http.NewRequest("POST", "/api/v1/marking/check", bytes.NewBufferString(`{"code":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })

	got, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusGatewayTimeout)
	}
	if !bytes.Equal(got, []byte(`{"message":"Gateway Timeout","code":504}`)) {
		t.Fatalf("body = %q, want %q", got, `{"message":"Gateway Timeout","code":504}`)
	}
}
