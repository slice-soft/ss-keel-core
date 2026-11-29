package core

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterDocsRoutes(t *testing.T) {
	t.Run("registers docs routes when enabled", func(t *testing.T) {
		app := New(KConfig{
			DisableHealth: true,
			Env:           "development",
			Docs: DocsConfig{
				Path:    "/docs",
				Title:   "Docs",
				Version: "1.0.0",
			},
		})

		app.registerDocsRoutes()

		resp, err := app.Fiber().Test(httptest.NewRequest("GET", "/docs/openapi.json", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("openapi status = %d, want %d", resp.StatusCode, http.StatusOK)
		}

		resp, err = app.Fiber().Test(httptest.NewRequest("GET", "/docs", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("docs status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
	})

	t.Run("does not register docs routes in production", func(t *testing.T) {
		app := New(KConfig{
			DisableHealth: true,
			Env:           "production",
		})

		app.registerDocsRoutes()

		resp, err := app.Fiber().Test(httptest.NewRequest("GET", "/docs/openapi.json", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("openapi status = %d, want %d", resp.StatusCode, http.StatusNotFound)
		}
	})
}

func TestShutdownRunsHooks(t *testing.T) {
	app := New(KConfig{DisableHealth: true})
	called := 0

	app.OnShutdown(func(context.Context) error {
		called++
		return nil
	})
	app.OnShutdown(func(context.Context) error {
		called++
		return nil
	})

	// App is not listening in this test; shutdown may return an error depending
	// on Fiber internals, but hooks must run regardless.
	_ = app.shutdown()

	if called != 2 {
		t.Fatalf("shutdown hooks called = %d, want 2", called)
	}
}

func TestListenReturnsErrorOnInvalidPort(t *testing.T) {
	app := New(KConfig{
		DisableHealth: true,
		Port:          -1,
		Env:           "production",
	})
	s := &schedulerSpy{}
	app.RegisterScheduler(s)

	err := app.Listen()
	if err == nil {
		t.Fatal("Listen() should return error for invalid port")
	}
	if s.started {
		t.Fatal("scheduler Start() should not be called when port validation fails")
	}
}

func TestResolveListenPortWhenBusy(t *testing.T) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	busyPort := ln.Addr().(*net.TCPAddr).Port
	app := New(KConfig{
		DisableHealth: true,
		Port:          busyPort,
		Env:           "development",
	})

	if err := app.resolveListenPort(); err != nil {
		t.Fatal(err)
	}
	if app.config.Port == busyPort {
		t.Fatalf("expected fallback port when %d is busy", busyPort)
	}
	if app.config.Port < busyPort {
		t.Fatalf("port should not decrease: got %d, start %d", app.config.Port, busyPort)
	}
}

func TestFirstAvailablePort(t *testing.T) {
	t.Run("returns error for invalid start port", func(t *testing.T) {
		_, err := firstAvailablePort(-1, 10)
		if err == nil {
			t.Fatal("expected error for invalid start port")
		}
	})

	t.Run("returns error when maxChecks exhausted", func(t *testing.T) {
		ln, err := net.Listen("tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()

		busyPort := ln.Addr().(*net.TCPAddr).Port
		_, err = firstAvailablePort(busyPort, 1)
		if err == nil {
			t.Fatal("expected error when no port is available in scan window")
		}
	})
}

func TestResolveListenPort_ProductionDoesNotSwitch(t *testing.T) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	busy := ln.Addr().(*net.TCPAddr).Port

	app := New(KConfig{Port: busy, Env: "production", DisableHealth: true})
	err = app.resolveListenPort()
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("port %d is already in use", busy)) {
		t.Fatalf("expected an error for the busy port in production, got %v (port now %d)", err, app.config.Port)
	}
	if app.config.Port != busy {
		t.Fatalf("production switched port %d -> %d", busy, app.config.Port)
	}
}
