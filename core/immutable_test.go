package core

import (
	"net/http/httptest"
	"testing"

	"github.com/slice-soft/ss-keel-core/core/httpx"
)

// Middlewares that keep request values after the handler returns (trace
// exporters, request logs, background jobs) must not see them change when
// Fiber reuses its buffers for the next request.
func TestContextValuesSurviveTheRequest(t *testing.T) {
	run := func(s ServerConfig) []string {
		app := New(KConfig{DisableHealth: true, Server: s})
		var kept []string
		app.Fiber().Get("/:name", httpx.WrapHandler(func(c *httpx.Ctx) error {
			kept = append(kept, c.Path(), c.Params("name"), c.Get("X-Trace"), c.IP())
			return c.SendStatus(204)
		}))
		for _, name := range []string{"first-request-path", "second-path-xyz"} {
			req := httptest.NewRequest("GET", "/"+name, nil)
			req.Header.Set("X-Trace", "trace-"+name)
			req.Header.Set("X-Forwarded-For", "203.0.113.9")
			if _, err := app.Fiber().Test(req); err != nil {
				t.Fatal(err)
			}
		}
		return kept
	}
	want := []string{"/first-request-path", "first-request-path", "trace-first-request-path", "203.0.113.9"}
	got := run(ServerConfig{ProxyHeader: "X-Forwarded-For", TrustedProxies: "0.0.0.0"})
	for i, w := range want {
		if got[i] != w {
			t.Errorf("value %d of the first request changed: got %q, want %q", i, got[i], w)
		}
	}
}

func TestZeroCopyIsOptIn(t *testing.T) {
	if !New(KConfig{DisableHealth: true}).Fiber().Config().Immutable {
		t.Fatal("context values must be immutable by default")
	}
	if New(KConfig{DisableHealth: true, Server: ServerConfig{ZeroCopy: true}}).Fiber().Config().Immutable {
		t.Fatal("server.zero-copy=true must turn Immutable off")
	}
}
