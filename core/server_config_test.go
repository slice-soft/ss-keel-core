package core

import (
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/slice-soft/ss-keel-core/core/httpx"
)

func TestServerTimeouts_DefaultsAndOverrides(t *testing.T) {
	cfg := New(KConfig{DisableHealth: true}).Fiber().Config()
	if cfg.ReadTimeout != 30*time.Second || cfg.IdleTimeout != 120*time.Second || cfg.WriteTimeout != 0 {
		t.Fatalf("defaults: read=%s idle=%s write=%s", cfg.ReadTimeout, cfg.IdleTimeout, cfg.WriteTimeout)
	}
	cfg = New(KConfig{DisableHealth: true, Server: ServerConfig{
		ReadTimeout: 5 * time.Second, WriteTimeout: time.Minute, IdleTimeout: -1,
	}}).Fiber().Config()
	if cfg.ReadTimeout != 5*time.Second || cfg.WriteTimeout != time.Minute || cfg.IdleTimeout != 0 {
		t.Fatalf("overrides: read=%s idle=%s write=%s", cfg.ReadTimeout, cfg.IdleTimeout, cfg.WriteTimeout)
	}
}

// A client that never finishes its headers is disconnected after ReadTimeout.
func TestServerTimeouts_SlowClientIsCutOff(t *testing.T) {
	app := New(KConfig{DisableHealth: true, Server: ServerConfig{ReadTimeout: 300 * time.Millisecond}})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Fiber().Listener(ln) }()
	defer func() { _ = app.Fiber().Shutdown() }()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("GET / HTTP/1.1\r\nHost: x\r\nX-Slow: ")); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	start := time.Now()
	_, _ = io.ReadAll(conn) // returns when the server closes the connection
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("slow client kept the connection for %s", elapsed)
	}
}

func clientIP(t *testing.T, s ServerConfig, headers map[string]string) string {
	t.Helper()
	app := New(KConfig{DisableHealth: true, Server: s})
	app.Fiber().Get("/ip", httpx.WrapHandler(func(c *httpx.Ctx) error { return c.SendString(c.IP()) }))
	req := httptest.NewRequest("GET", "/ip", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Fiber().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

// app.Test connects from 0.0.0.0, which stands in for the proxy here.
func TestProxy_ClientIsTheRightmostUntrustedHop(t *testing.T) {
	trusted := ServerConfig{ProxyHeader: "X-Forwarded-For", TrustedProxies: "0.0.0.0, 10.0.0.0/8"}

	// The client prepends a fake address; the proxy appends the real one.
	if got := clientIP(t, trusted, map[string]string{"X-Forwarded-For": "6.6.6.6, 203.0.113.7"}); got != "203.0.113.7" {
		t.Fatalf("spoofed left entry won: %s", got)
	}
	// Two proxies in the chain.
	if got := clientIP(t, trusted, map[string]string{"X-Forwarded-For": "203.0.113.7, 10.1.2.3"}); got != "203.0.113.7" {
		t.Fatalf("chain: got %s", got)
	}
	// No header: the peer address.
	if got := clientIP(t, trusted, nil); got != "0.0.0.0" {
		t.Fatalf("no header: got %s", got)
	}
}

func TestProxy_HeaderFromAnUntrustedPeerIsIgnored(t *testing.T) {
	s := ServerConfig{ProxyHeader: "X-Forwarded-For", TrustedProxies: "10.0.0.0/8"}
	if got := clientIP(t, s, map[string]string{"X-Forwarded-For": "203.0.113.7"}); got != "0.0.0.0" {
		t.Fatalf("untrusted peer set the client IP: %s", got)
	}
}

func TestProxy_XRealIPAndPrivateKeyword(t *testing.T) {
	s := ServerConfig{ProxyHeader: "X-Real-IP", TrustedProxies: "private, 0.0.0.0"}
	if got := clientIP(t, s, map[string]string{"X-Real-IP": "198.51.100.4"}); got != "198.51.100.4" {
		t.Fatalf("X-Real-IP: got %s", got)
	}
	if n := len(trustedProxies("private")); n != len(privateRanges) {
		t.Fatalf("private expands to %d ranges", n)
	}
}

func TestProxy_NoPeerHeaderWithoutProxyHeader(t *testing.T) {
	if got := clientIP(t, ServerConfig{}, map[string]string{"X-Forwarded-For": "203.0.113.7"}); got != "0.0.0.0" {
		t.Fatalf("X-Forwarded-For trusted with no proxy configured: %s", got)
	}
}

func TestProxy_MisconfigurationPanicsAtStartup(t *testing.T) {
	for name, s := range map[string]ServerConfig{
		"header without proxies": {ProxyHeader: "X-Forwarded-For"},
		"unreadable proxy":       {ProxyHeader: "X-Forwarded-For", TrustedProxies: "not-an-ip"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				msg, _ := recover().(string)
				if !strings.Contains(msg, "server.trusted-proxies") {
					t.Fatalf("expected a panic naming server.trusted-proxies, got %q", msg)
				}
			}()
			New(KConfig{DisableHealth: true, Server: s})
		})
	}
}
