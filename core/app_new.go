package core

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/gofiber/fiber/v2/utils"
	"github.com/slice-soft/ss-keel-core/core/httpx"
	"github.com/slice-soft/ss-keel-core/logger"
)

// New creates a new App instance with the given configuration.
func New(cfg KConfig) *App {
	cfg = applyDefaults(cfg)
	log := logger.NewLogger(cfg.isProduction())

	app := &App{
		config: cfg,
		logger: log,
		tracer: noopTracer{},
	}

	app.fiber = app.buildFiber()

	if !cfg.DisableHealth {
		app.registerHealth()
	}

	return app
}

func (a *App) buildFiber() *fiber.App {
	server := a.config.Server
	cfg := fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          a.errorHandler(),
		Immutable:             !server.ZeroCopy,
		ReadTimeout:           timeoutOr(server.ReadTimeout, defaultReadTimeout),
		WriteTimeout:          timeoutOr(server.WriteTimeout, 0),
		IdleTimeout:           timeoutOr(server.IdleTimeout, defaultIdleTimeout),
	}
	forwardedFor := proxyConfig(server, &cfg)
	f := fiber.New(cfg)

	if forwardedFor != nil {
		f.Use(forwardedFor)
	}
	f.Use(requestid.New())
	f.Use(a.keelLogger())
	f.Use(recover.New())
	if !a.config.CORS.Disabled {
		f.Use(cors.New(corsMiddlewareConfig(a.config.CORS)))
	}
	f.Use(a.translatorMiddleware())

	return f
}

func (a *App) errorHandler() fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		var re *httpx.RequestError
		if errors.As(err, &re) {
			a.logger.Warn("HTTP Error [%d]: %s", re.StatusCode, re.Message)
			body := fiber.Map{
				"status_code": re.StatusCode,
				"code":        re.Code,
				"message":     re.Message,
			}
			if len(re.Errors) > 0 {
				body["errors"] = re.Errors
			}
			return c.Status(re.StatusCode).JSON(body)
		}

		var ke *KError
		if errors.As(err, &ke) {
			if ke.StatusCode >= fiber.StatusInternalServerError {
				// Error() includes the cause, which the response leaves out.
				a.logger.ErrorNoExit("HTTP Error [%d]: %s", ke.StatusCode, ke.Error())
			} else {
				a.logger.Warn("HTTP Error [%d]: %s", ke.StatusCode, ke.Message)
			}
			return c.Status(ke.StatusCode).JSON(fiber.Map{
				"status_code": ke.StatusCode,
				"code":        ke.Code,
				"message":     ke.Message,
			})
		}

		code := fiber.StatusInternalServerError
		message := err.Error()
		var fe *fiber.Error
		if errors.As(err, &fe) {
			code = fe.Code
			message = fe.Message
		}
		switch {
		case fe != nil && isMalformedRequest(fe.Message):
			// fasthttp quotes the raw request, headers and cookies included,
			// in this message: neither the client nor the log gets it.
			message = utils.StatusMessage(code)
			a.logger.Warn("HTTP Error [%d]: malformed request from %s", code, c.IP())
		case code >= fiber.StatusInternalServerError:
			// A plain error can carry SQL, file paths or upstream responses:
			// it is logged, but not sent to the client.
			a.logger.ErrorNoExit("HTTP Error [%d]: %s", code, err.Error())
			if fe == nil {
				message = utils.StatusMessage(code)
			}
		default:
			a.logger.Warn("HTTP Error [%d]: %s", code, message)
		}
		return c.Status(code).JSON(fiber.Map{
			"status_code": code,
			"message":     message,
		})
	}
}

func (a *App) translatorMiddleware() fiber.Handler {
	// Inject translator into locals so Ctx.T() can access it.
	return func(c *fiber.Ctx) error {
		if a.translator != nil {
			c.Locals("_keel_translator", a.translator)
		}
		return c.Next()
	}
}

// isMalformedRequest matches the errors fasthttp raises before routing, when
// the request line or headers cannot be parsed.
func isMalformedRequest(message string) bool {
	return strings.HasPrefix(message, "error when reading request headers") ||
		strings.HasPrefix(message, "error when reading request body") ||
		strings.HasPrefix(message, "cannot parse")
}
