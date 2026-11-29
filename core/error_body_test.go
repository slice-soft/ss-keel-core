package core

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/slice-soft/ss-keel-core/core/httpx"
)

func appWith(method, path string, h func(*httpx.Ctx) error) *App {
	app := New(KConfig{DisableHealth: true})
	app.Fiber().Add(method, path, httpx.WrapHandler(h))
	return app
}

func doJSON(t *testing.T, app *App, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Fiber().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("response is not JSON: %q", raw)
	}
	return resp.StatusCode, out
}

type signupDTO struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
}

func signupHandler(c *httpx.Ctx) error {
	var in signupDTO
	if err := c.ParseBody(&in); err != nil {
		return err
	}
	return c.OK(in)
}

func TestParseBody_ValidationErrorsReachTheClient(t *testing.T) {
	app := appWith("POST", "/signup", signupHandler)

	code, body := doJSON(t, app, "POST", "/signup", `{"email":"nope"}`)
	if code != 422 {
		t.Fatalf("status = %d, want 422", code)
	}
	if body["code"] != "VALIDATION_ERROR" || body["message"] != "validation error" {
		t.Fatalf("unexpected body: %v", body)
	}
	fields, _ := body["errors"].([]any)
	if len(fields) != 2 {
		t.Fatalf("expected 2 field errors, got %v", body["errors"])
	}
	first, _ := fields[0].(map[string]any)
	if first["field"] == nil || first["message"] == nil {
		t.Fatalf("field error lacks field/message: %v", first)
	}
}

func TestParseBody_InvalidJSONKeepsItsMessage(t *testing.T) {
	app := appWith("POST", "/signup", signupHandler)

	code, body := doJSON(t, app, "POST", "/signup", `{bad`)
	if code != 400 || body["message"] != "invalid request body" || body["code"] != "BAD_REQUEST" {
		t.Fatalf("got %d %v", code, body)
	}
}

// Without the Keel error handler the status code must still be right.
func TestParseBody_PlainFiberKeepsStatus(t *testing.T) {
	f := fiber.New()
	f.Post("/signup", httpx.WrapHandler(signupHandler))
	req := httptest.NewRequest("POST", "/signup", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := f.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 422 {
		t.Fatalf("status = %d, want 422", resp.StatusCode)
	}
}

func TestErrorHandler_PlainErrorIsNotSentToTheClient(t *testing.T) {
	app := appWith("GET", "/boom", func(c *httpx.Ctx) error {
		return errors.New(`pq: relation "secret_table" does not exist`)
	})

	code, body := doJSON(t, app, "GET", "/boom", "")
	if code != 500 {
		t.Fatalf("status = %d", code)
	}
	if strings.Contains(body["message"].(string), "secret_table") {
		t.Fatalf("internal error leaked to the client: %v", body)
	}
}

func TestErrorHandler_FiberErrorMessageIsKept(t *testing.T) {
	app := appWith("GET", "/teapot", func(c *httpx.Ctx) error {
		return fiber.NewError(fiber.StatusTeapot, "short and stout")
	})
	code, body := doJSON(t, app, "GET", "/teapot", "")
	if code != 418 || body["message"] != "short and stout" {
		t.Fatalf("got %d %v", code, body)
	}
}

func TestErrorHandler_InternalKErrorHidesCause(t *testing.T) {
	app := appWith("GET", "/k", func(c *httpx.Ctx) error {
		return Internal("failed to list users", errors.New("dial tcp 10.0.0.5:5432: refused"))
	})
	code, body := doJSON(t, app, "GET", "/k", "")
	if code != 500 || body["message"] != "failed to list users" {
		t.Fatalf("got %d %v", code, body)
	}
}

// fasthttp reports unparsable requests with the raw request quoted in the
// message, Authorization header included.
func TestErrorHandler_MalformedRequestIsNotReflected(t *testing.T) {
	app := appWith("GET", "/raw", func(c *httpx.Ctx) error {
		return fiber.NewError(400, `error when reading request headers: unsupported HTTP version in "GET / HTTP/1.1\r\nAuthorization: Bearer top-secret\r\n"`)
	})
	code, body := doJSON(t, app, "GET", "/raw", "")
	if code != 400 || body["message"] != "Bad Request" {
		t.Fatalf("got %d %v", code, body)
	}
}
