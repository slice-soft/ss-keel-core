package core

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2/middleware/cors"
)

// corsMiddlewareConfig turns a CORSConfig into the Fiber middleware config.
// An explicit list, a pattern and a function are merged into one
// AllowOriginsFunc, so any of them may admit an origin. It panics on a setup
// the middleware would reject, so the mistake shows at startup with the
// property names to fix.
func corsMiddlewareConfig(c CORSConfig) cors.Config {
	cfg := cors.Config{
		AllowCredentials: c.AllowCredentials,
		AllowHeaders:     c.AllowHeaders,
		ExposeHeaders:    c.ExposeHeaders,
		MaxAge:           c.MaxAge,
	}

	var origins []string
	wildcard := false
	for _, o := range strings.Split(c.AllowOrigins, ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		switch o {
		case "":
		case "*":
			wildcard = true
		default:
			origins = append(origins, strings.ToLower(o))
		}
	}

	var pattern *regexp.Regexp
	if p := strings.TrimSpace(c.AllowOriginsPattern); p != "" {
		re, err := regexp.Compile("^(?:" + p + ")$")
		if err != nil {
			panic(fmt.Sprintf("keel: invalid cors.allow-origins-pattern %q: %v", p, err))
		}
		pattern = re
	}

	if pattern == nil && c.AllowOriginsFunc == nil && (wildcard || len(origins) == 0) {
		if c.AllowCredentials {
			panic("keel: cors.allow-credentials=true needs explicit origins: set cors.allow-origins to a list (not *) or cors.allow-origins-pattern")
		}
		cfg.AllowOrigins = "*"
		return cfg
	}

	cfg.AllowOriginsFunc = func(origin string) bool {
		o := strings.ToLower(origin)
		for _, allowed := range origins {
			if o == allowed {
				return true
			}
		}
		if wildcard && !c.AllowCredentials {
			return true
		}
		if pattern != nil && pattern.MatchString(o) {
			return true
		}
		return c.AllowOriginsFunc != nil && c.AllowOriginsFunc(origin)
	}
	return cfg
}
