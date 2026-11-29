package core

import (
	"github.com/gofiber/fiber/v2"
	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core/httpx"
)

// Group is a set of routes sharing a common path prefix and middlewares.
type Group struct {
	prefix      string
	middlewares []fiber.Handler
	app         *App
}

// Group creates a new route group with the given prefix and optional middlewares.
// A group created inside a module mounted with Group.Use nests under that group:
// it inherits its prefix and runs its middlewares first.
func (a *App) Group(prefix string, middlewares ...fiber.Handler) *Group {
	if parent := a.groupScope; parent != nil {
		prefix = parent.prefix + prefix
		middlewares = append(append([]fiber.Handler{}, parent.middlewares...), middlewares...)
	}
	return &Group{prefix: prefix, middlewares: middlewares, app: a}
}

// RegisterController registers a controller's routes under the group prefix,
// prepending the group middlewares before each route's own middlewares.
func (g *Group) RegisterController(c contracts.Controller[httpx.Route]) {
	for _, route := range c.Routes() {
		g.app.addRoute(route.WithPathPrefix(g.prefix).PrependMiddlewares(g.middlewares...))
	}
}

// Use registers a module under the group: every controller the module
// registers gets the group prefix, and the group middlewares run before the
// route's own.
func (g *Group) Use(m contracts.Module[*App]) {
	previous := g.app.groupScope
	g.app.groupScope = g
	defer func() { g.app.groupScope = previous }()
	m.Register(g.app)
}
