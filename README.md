<img src="https://cdn.slicesoft.dev/boat.svg" width="400" />

# Keel

Keel is a Go framework for building REST APIs with modular 
architecture, automatic OpenAPI, and built-in validation.

[![CI](https://github.com/slice-soft/ss-keel-core/actions/workflows/ci.yml/badge.svg)](https://github.com/slice-soft/ss-keel-core/actions)
[![Release](https://img.shields.io/github/v/release/slice-soft/ss-keel-core)](https://github.com/slice-soft/ss-keel-core/releases)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
[![Go Report Card](https://goreportcard.com/badge/github.com/slice-soft/ss-keel-core)](https://goreportcard.com/report/github.com/slice-soft/ss-keel-core)
[![Go Reference](https://pkg.go.dev/badge/github.com/slice-soft/ss-keel-core.svg)](https://pkg.go.dev/github.com/slice-soft/ss-keel-core)
![License](https://img.shields.io/badge/License-MIT-green)
![Made in Colombia](https://img.shields.io/badge/Made%20in-Colombia-FCD116?labelColor=003893)
[![Sponsor](https://img.shields.io/badge/Sponsor-SS--Keel-003893?logo=github-sponsors&logoColor=green)](https://github.com/sponsors/slice-soft)

Current stable release: `v0.11.0` (2026-03-25)

## Philosophy
Go is excellent at giving you the tools to build anything. Keel is opinionated about *how* to organize it.

**Structure over flexibility** — a clear module → controller → service → repository pattern so any developer can navigate the codebase without a map.

**Explicit over magic** — no decorators, no reflection tricks, no code generation. Everything is plain Go that you can read and understand.

**Documentation as a first-class citizen** — OpenAPI is generated at runtime from your route definitions. If the route exists, the docs exist.

**Idiomatic Go** — builder pattern, interfaces, standard library where possible. No compromises on how Go should feel.

## Getting Started

```bash
keel new my-app
cd my-app && go run ./cmd/
```

Or install manually:

```bash
go get github.com/slice-soft/ss-keel-core
```

A minimal Keel application:

```go
package main

import (
    "github.com/slice-soft/ss-keel-core/core"
    "github.com/slice-soft/ss-keel-core/httpx"
    "github.com/slice-soft/ss-keel-core/logger"
)

func main() {
    app := core.New(core.Config{Name: "my-app", Port: 7331})
    appLogger := logger.New(app.Config())

    app.RegisterController(httpx.NewController("/api").
        Add(httpx.GET("/hello", func(c *httpx.Ctx) error {
            return c.OK(map[string]string{"message": "hello, keel"})
        })),
    )

    app.Start(appLogger)
}
```

Documentation:

- Getting started: [docs.keel-go.dev/en/guides/getting-started](https://docs.keel-go.dev/en/guides/getting-started/)
- API reference: [docs.keel-go.dev/en/reference](https://docs.keel-go.dev/en/reference/)


## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for setup and repository-specific rules.
The base workflow, commit conventions, and community standards live in [ss-community](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md).

## Community

- 💬 **Questions and chat:** [SliceSoft Discord](https://discord.gg/JTTXyX5cEQ), channel `#help`
- 🐛 **Bugs, ideas and proposals:** [open an issue](https://github.com/slice-soft/ss-keel-core/issues/new/choose)
- 📜 **Governance:** the rules for every SliceSoft project live in [ss-community](https://github.com/slice-soft/ss-community). Key documents:

| Document | |
|---|---|
| [CONTRIBUTING.md](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md) | Workflow, commit conventions, and PR guidelines |
| [GOVERNANCE.md](https://github.com/slice-soft/ss-community/blob/main/GOVERNANCE.md) | Decision-making, roles, and release process |
| [CODE_OF_CONDUCT.md](https://github.com/slice-soft/ss-community/blob/main/CODE_OF_CONDUCT.md) | Community standards |
| [VERSIONING.md](https://github.com/slice-soft/ss-community/blob/main/VERSIONING.md) | SemVer policy and breaking changes |
| [SECURITY.md](https://github.com/slice-soft/ss-community/blob/main/SECURITY.md) | How to report vulnerabilities |
| [MAINTAINERS.md](https://github.com/slice-soft/ss-community/blob/main/MAINTAINERS.md) | Active maintainers |
