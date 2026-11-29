package core

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core/httpx"
)

type pingModule struct{ path string }

func (m pingModule) Register(app *App) {
	app.RegisterController(contracts.ControllerFunc[httpx.Route](func() []httpx.Route {
		return []httpx.Route{httpx.GET(m.path, func(c *httpx.Ctx) error { return c.OK(nil) })}
	}))
}

// nestedModule creates its own group from inside a grouped registration.
type nestedModule struct{}

func (nestedModule) Register(app *App) {
	app.Group("/admin").Use(pingModule{path: "/stats"})
}

func status(t *testing.T, app *App, method, url string, header ...string) int {
	t.Helper()
	req := httptest.NewRequest(method, url, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := app.Fiber().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode
}

func denyWithoutToken(c *fiber.Ctx) error {
	if c.Get("Authorization") == "" {
		return fiber.ErrUnauthorized
	}
	return c.Next()
}

func TestGroupUse_ModuleRoutesGetGroupPrefix(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	app.Group("/api/v1").Use(pingModule{path: "/users"})

	if got := status(t, app, "GET", "/api/v1/users"); got != http.StatusOK {
		t.Fatalf("GET /api/v1/users = %d, want 200", got)
	}
	if got := status(t, app, "GET", "/users"); got != http.StatusNotFound {
		t.Fatalf("GET /users = %d, want 404 (route must only exist under the group prefix)", got)
	}
}

// A module mounted on a protected group must not be reachable without the guard.
func TestGroupUse_ModuleRoutesGetGroupMiddlewares(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	app.Group("/api", denyWithoutToken).Use(pingModule{path: "/users"})

	if got := status(t, app, "GET", "/api/users"); got != http.StatusUnauthorized {
		t.Fatalf("GET /api/users without token = %d, want 401", got)
	}
	if got := status(t, app, "GET", "/api/users", "Authorization", "Bearer x"); got != http.StatusOK {
		t.Fatalf("GET /api/users with token = %d, want 200", got)
	}
}

func TestGroupUse_NestedGroupsCompose(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	app.Group("/api", denyWithoutToken).Use(nestedModule{})

	if got := status(t, app, "GET", "/api/admin/stats", "Authorization", "Bearer x"); got != http.StatusOK {
		t.Fatalf("GET /api/admin/stats = %d, want 200", got)
	}
	if got := status(t, app, "GET", "/api/admin/stats"); got != http.StatusUnauthorized {
		t.Fatalf("nested group lost the outer middleware: got %d, want 401", got)
	}
}

func TestGroupUse_ScopeEndsAfterModule(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	app.Group("/api", denyWithoutToken).Use(pingModule{path: "/users"})
	app.Use(pingModule{path: "/public"})

	if got := status(t, app, "GET", "/public"); got != http.StatusOK {
		t.Fatalf("GET /public = %d, want 200 (module registered after the group must not inherit it)", got)
	}
}

func TestGroupUse_RecordsPrefixedRoutesForOpenAPI(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	app.Group("/api").Use(pingModule{path: "/users"})

	for _, r := range app.routes {
		if r.Path() == "/api/users" {
			return
		}
	}
	t.Fatalf("OpenAPI routes do not contain /api/users: %v", app.routes)
}
