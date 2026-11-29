package core

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core/httpx"
)

// Use registers a module into the app.
func (a *App) Use(m contracts.Module[*App]) {
	m.Register(a)
}

// RegisterController registers all routes from a controller into the app.
// Inside a module mounted with Group.Use, the routes get that group's prefix
// and middlewares.
func (a *App) RegisterController(c contracts.Controller[httpx.Route]) {
	if a.groupScope != nil {
		a.groupScope.RegisterController(c)
		return
	}
	for _, route := range c.Routes() {
		a.addRoute(route)
	}
}

func (a *App) addRoute(route httpx.Route) {
	a.routes = append(a.routes, route)
	handlers := append(append([]fiber.Handler{}, route.Middlewares()...), httpx.WrapHandler(route.Handler()))
	a.fiber.Add(route.Method(), route.Path(), handlers...)
	a.logger.Debug("Route registered: [%s] %s", route.Method(), route.Path())
}

// OnShutdown registers a hook that is called during graceful shutdown.
func (a *App) OnShutdown(fn func(context.Context) error) {
	a.shutdownHooks = append(a.shutdownHooks, fn)
}

// SetMetricsCollector sets the metrics collector.
func (a *App) SetMetricsCollector(mc contracts.MetricsCollector) {
	a.metricsCollector = mc
}

// SetTracer sets the tracer. If never called, a noop tracer is used.
func (a *App) SetTracer(t contracts.Tracer) {
	a.tracer = t
}

// Tracer returns the configured tracer (never nil).
func (a *App) Tracer() contracts.Tracer {
	return a.tracer
}

// SetTranslator sets the i18n translator.
func (a *App) SetTranslator(t contracts.Translator) {
	a.translator = t
}

// RegisterScheduler registers a scheduler that will be started in Listen()
// and stopped on shutdown.
func (a *App) RegisterScheduler(s contracts.Scheduler) {
	a.scheduler = s
	a.OnShutdown(func(ctx context.Context) error {
		s.Stop(ctx)
		return nil
	})
}
