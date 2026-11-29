package core

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func preflight(t *testing.T, app *App, origin string) (allowOrigin, allowCredentials string) {
	t.Helper()
	req := httptest.NewRequest("OPTIONS", "/anything", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", "POST")
	resp, err := app.Fiber().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp.Header.Get("Access-Control-Allow-Origin"), resp.Header.Get("Access-Control-Allow-Credentials")
}

func TestCORS_DefaultAllowsAnyOrigin(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	if got, _ := preflight(t, app, "https://anywhere.test"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
	}
}

func TestCORS_ListPatternAndCredentials(t *testing.T) {
	app := New(KConfig{DisableHealth: true, CORS: CORSConfig{
		AllowOrigins:        "http://localhost:4200, http://127.0.0.1:4200",
		AllowOriginsPattern: `https://([a-z0-9-]+\.)?minga\.com`,
		AllowCredentials:    true,
	}})

	for _, origin := range []string{"http://localhost:4200", "https://minga.com", "https://cabildo-1.minga.com"} {
		got, creds := preflight(t, app, origin)
		if got != origin || creds != "true" {
			t.Errorf("origin %s: allow-origin=%q credentials=%q", origin, got, creds)
		}
	}
	for _, origin := range []string{"https://evil.test", "https://minga.com.evil.test", "http://localhost:4201"} {
		if got, _ := preflight(t, app, origin); got != "" {
			t.Errorf("origin %s must be rejected, got allow-origin=%q", origin, got)
		}
	}
}

func TestCORS_FuncIsCombined(t *testing.T) {
	app := New(KConfig{DisableHealth: true, CORS: CORSConfig{
		AllowOrigins:     "https://a.test",
		AllowOriginsFunc: func(o string) bool { return o == "https://b.test" },
	}})
	for _, o := range []string{"https://a.test", "https://b.test"} {
		if got, _ := preflight(t, app, o); got != o {
			t.Errorf("origin %s: got %q", o, got)
		}
	}
}

func TestCORS_CredentialsWithWildcardPanicsWithPropertyNames(t *testing.T) {
	defer func() {
		r := recover()
		msg, _ := r.(string)
		if msg == "" || !strings.Contains(msg, "cors.allow-origins") {
			t.Fatalf("expected a panic naming cors.allow-origins, got %v", r)
		}
	}()
	New(KConfig{DisableHealth: true, CORS: CORSConfig{AllowCredentials: true}})
}

func TestCORS_Disabled(t *testing.T) {
	app := New(KConfig{DisableHealth: true, CORS: CORSConfig{Disabled: true}})
	if got, _ := preflight(t, app, "https://anywhere.test"); got != "" {
		t.Fatalf("CORS disabled but got allow-origin %q", got)
	}
}
