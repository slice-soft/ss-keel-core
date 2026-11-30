package core

import "time"

type KConfig struct {
	DisableHealth bool
	Port          int    `keel:"server.port,required"`
	ServiceName   string `keel:"app.name,required"`
	Env           string `keel:"app.env,required"`
	Docs          DocsConfig
	CORS          CORSConfig
	Server        ServerConfig
}

// ServerConfig tunes the HTTP server.
type ServerConfig struct {
	// ReadTimeout bounds reading a whole request, headers and body. A client
	// that sends slowly (slowloris) is cut off. Zero uses 30s; negative disables.
	ReadTimeout time.Duration `keel:"server.read-timeout"`
	// WriteTimeout bounds writing a response. Zero or negative disables it, the
	// default: it would cut SSE streams and large downloads.
	WriteTimeout time.Duration `keel:"server.write-timeout"`
	// IdleTimeout closes keep-alive connections idle this long. Zero uses 120s;
	// negative disables.
	IdleTimeout time.Duration `keel:"server.idle-timeout"`

	// ZeroCopy lets Fiber return strings that point into its request buffers
	// (fiber.Config.Immutable = false). Faster, but every value from the
	// context — Path, Params, Get, Query, IP, Body — is valid only until the
	// handler returns: keeping one (a goroutine, a cache, a trace exporter)
	// reads another request's bytes later. Off by default.
	ZeroCopy bool `keel:"server.zero-copy"`

	// ProxyHeader names the header a reverse proxy sets with the client IP,
	// e.g. X-Forwarded-For or X-Real-IP. Empty: the client IP is the peer address.
	ProxyHeader string `keel:"server.proxy-header"`
	// TrustedProxies lists the proxies allowed to set ProxyHeader: IPs, CIDRs,
	// or "private" (loopback, RFC 1918, CGNAT 100.64/10, IPv6 ULA). Required
	// with ProxyHeader: a header from anyone else is ignored.
	TrustedProxies string `keel:"server.trusted-proxies"`
}

const (
	defaultReadTimeout = 30 * time.Second
	defaultIdleTimeout = 120 * time.Second
)

func timeoutOr(d, def time.Duration) time.Duration {
	switch {
	case d < 0:
		return 0
	case d == 0:
		return def
	}
	return d
}

// CORSConfig configures the CORS middleware every App mounts. The zero value
// allows any origin without credentials.
type CORSConfig struct {
	// AllowOrigins is a comma-separated list of origins, or "*" (the default).
	AllowOrigins string `keel:"cors.allow-origins"`
	// AllowOriginsPattern is a regular expression matched against the whole
	// Origin header, e.g. `https://([a-z0-9-]+\.)?example\.com`.
	AllowOriginsPattern string `keel:"cors.allow-origins-pattern"`
	// AllowOriginsFunc decides dynamically; it is combined with the two above.
	AllowOriginsFunc func(origin string) bool
	// AllowCredentials requires explicit origins: it cannot be used with "*".
	AllowCredentials bool   `keel:"cors.allow-credentials"`
	AllowHeaders     string `keel:"cors.allow-headers"`
	ExposeHeaders    string `keel:"cors.expose-headers"`
	MaxAge           int    `keel:"cors.max-age"`
	// Disabled skips the middleware, e.g. when a gateway already answers CORS.
	Disabled bool `keel:"cors.disabled"`
}

type DocsConfig struct {
	Path        string `keel:"docs.path,required"`
	Title       string `keel:"docs.title,required"`
	Version     string `keel:"docs.version,required"`
	Description string `keel:"docs.description"`
	Contact     *DocsContact
	License     *DocsLicense
	Servers     []string // format: "https://api.example.com - Description"
	Tags        []DocsTag
}

type DocsContact struct {
	Name  string
	URL   string
	Email string
}

type DocsLicense struct {
	Name string
	URL  string
}

type DocsTag struct {
	Name        string
	Description string
}

// applyDefaults fills in default values for any missing configuration options.
func applyDefaults(cfg KConfig) KConfig {
	if cfg.Port == 0 {
		cfg.Port = 3000
	}
	if cfg.Env == "" {
		cfg.Env = "development"
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "Keel App"
	}
	if cfg.Docs.Path == "" {
		cfg.Docs.Path = "/docs"
	}
	if cfg.Docs.Title == "" {
		cfg.Docs.Title = cfg.ServiceName
	}
	if cfg.Docs.Version == "" {
		cfg.Docs.Version = "1.0.0"
	}
	return cfg
}

// isProduction returns true if the environment is production.
func (c KConfig) isProduction() bool { return c.Env == "production" }

// docsEnabled returns true if API documentation should be generated.
func (c KConfig) docsEnabled() bool { return !c.isProduction() }
