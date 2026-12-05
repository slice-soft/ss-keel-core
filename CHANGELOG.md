# Changelog

## [0.17.0](https://github.com/slice-soft/ss-keel-core/compare/v0.16.0...v0.17.0) (2026-12-05)


### Features

* **contracts:** mail contracts for ss-keel-mail (template, batch, scheduled) ([#49](https://github.com/slice-soft/ss-keel-core/issues/49)) ([967ad78](https://github.com/slice-soft/ss-keel-core/commit/967ad78bcacdf476356909c955f27045152564d9))
* **contracts:** template, batch and scheduled mailers; Send returns SendResult ([967ad78](https://github.com/slice-soft/ss-keel-core/commit/967ad78bcacdf476356909c955f27045152564d9))

## [0.16.0](https://github.com/slice-soft/ss-keel-core/compare/v0.15.0...v0.16.0) (2026-11-30)


### Features

* require Go 1.26 ([#47](https://github.com/slice-soft/ss-keel-core/issues/47)) ([d673e20](https://github.com/slice-soft/ss-keel-core/commit/d673e20a162d2b0c6d7080b82939bfb28cf79d46))

## [0.15.0](https://github.com/slice-soft/ss-keel-core/compare/v0.14.0...v0.15.0) (2026-11-30)


### Features

* context values are copies by default (server.zero-copy opt-in) ([#45](https://github.com/slice-soft/ss-keel-core/issues/45)) ([bdfc753](https://github.com/slice-soft/ss-keel-core/commit/bdfc753184bb292977dd123e38009cc750dd9d22))


### Bug Fixes

* make context values immutable by default ([bdfc753](https://github.com/slice-soft/ss-keel-core/commit/bdfc753184bb292977dd123e38009cc750dd9d22))

## [0.14.0](https://github.com/slice-soft/ss-keel-core/compare/v0.13.0...v0.14.0) (2026-11-30)


### Features

* server timeouts and trusted reverse proxies ([#43](https://github.com/slice-soft/ss-keel-core/issues/43)) ([6a0dbc6](https://github.com/slice-soft/ss-keel-core/commit/6a0dbc6ba36eab571c94679663fb74be82015e46))

## [0.13.0](https://github.com/slice-soft/ss-keel-core/compare/v0.12.0...v0.13.0) (2026-11-29)


### Features

* group modules get prefix and guards, error bodies keep detail, configurable CORS ([#41](https://github.com/slice-soft/ss-keel-core/issues/41)) ([11cbf50](https://github.com/slice-soft/ss-keel-core/commit/11cbf5007218748ee04f447d3410783ac80b1f3e))

## [0.12.0](https://github.com/slice-soft/ss-keel-core/compare/v0.11.0...v0.12.0) (2026-05-06)


### Features

* implement resolveStatus function for accurate HTTP status code handling and add tests ([#38](https://github.com/slice-soft/ss-keel-core/issues/38)) ([de2341a](https://github.com/slice-soft/ss-keel-core/commit/de2341ad8f79fa1d1055368ffb4bba7f2fdb7ce2))

## [0.11.0](https://github.com/slice-soft/ss-keel-core/compare/v0.10.0...v0.11.0) (2026-03-25)


### Features

* add environment variable helpers and application properties loading functionality ([#35](https://github.com/slice-soft/ss-keel-core/issues/35)) ([3508b4e](https://github.com/slice-soft/ss-keel-core/commit/3508b4e56e4d150c3e8f367b037c23f800659bb2))

## [0.10.0](https://github.com/slice-soft/ss-keel-core/compare/v0.9.0...v0.10.0) (2026-03-25)


### Features

* refactor debuggable interface and add PanelComponent for improved rendering ([#33](https://github.com/slice-soft/ss-keel-core/issues/33)) ([fd1dee5](https://github.com/slice-soft/ss-keel-core/commit/fd1dee534878d3dc639df8b1df39167f485ea6f3))

## [0.9.0](https://github.com/slice-soft/ss-keel-core/compare/v0.8.0...v0.9.0) (2026-03-25)


### Features

* add core contracts for addons including Addon, Debuggable, and Manifestable interfaces ([#31](https://github.com/slice-soft/ss-keel-core/issues/31)) ([f6b78c8](https://github.com/slice-soft/ss-keel-core/commit/f6b78c8910244c9676ac6bee3b0e84915a2e9c16))

## [0.8.0](https://github.com/slice-soft/ss-keel-core/compare/v0.7.0...v0.8.0) (2026-03-25)


### Features

* implement configuration loading from keel.toml and environment variables ([#28](https://github.com/slice-soft/ss-keel-core/issues/28)) ([a830eaf](https://github.com/slice-soft/ss-keel-core/commit/a830eaf5029d5b7d32884b11e5058ab05e96341e))

## [0.7.0](https://github.com/slice-soft/ss-keel-core/compare/v0.6.0...v0.7.0) (2026-03-15)


### Features

* add configuration module ([b63a7ad](https://github.com/slice-soft/ss-keel-core/commit/b63a7ad0c587bdfe4b8d7f2d6f12bbc384018522))
* add contract and delete alias ([#17](https://github.com/slice-soft/ss-keel-core/issues/17)) ([c485e6e](https://github.com/slice-soft/ss-keel-core/commit/c485e6ed872df4b9878a60fcd40b42f1b798684b))
* add core framework with routing and context handling ([035bc85](https://github.com/slice-soft/ss-keel-core/commit/035bc85c85b832c2dbea0a1bc00f3a1bcd5eca58))
* add logging module ([90ba29c](https://github.com/slice-soft/ss-keel-core/commit/90ba29cd83ed707db5e5e2d3cc7f01e22a9da424))
* add OpenAPI builder and Swagger UI support ([88a93b6](https://github.com/slice-soft/ss-keel-core/commit/88a93b6a8c1c481cd91d04570ddce1a2987d8e04))
* add patch method to repository ([#23](https://github.com/slice-soft/ss-keel-core/issues/23)) ([de96d5f](https://github.com/slice-soft/ss-keel-core/commit/de96d5fe160c25a66a138301fb0699fecdf96ba4))
* add TokenSigner interface for JWT signing in auth contract ([#21](https://github.com/slice-soft/ss-keel-core/issues/21)) ([0724a9c](https://github.com/slice-soft/ss-keel-core/commit/0724a9ce04da13d25a1c6e782bf5ffc9ef132bb9))
* add validation module ([2034dba](https://github.com/slice-soft/ss-keel-core/commit/2034dba471827a11d0637d7c4e63b6f342548f1e))
* core foundation upgrade ([8544efc](https://github.com/slice-soft/ss-keel-core/commit/8544efca7df76f807c76bb3060d0be9c214defaf))
* core foundation upgrade ([#9](https://github.com/slice-soft/ss-keel-core/issues/9)) ([8612ed6](https://github.com/slice-soft/ss-keel-core/commit/8612ed6d1292b4dbc5f3e6e36790ad0c89b1cbd1))


### Bug Fixes

* core feature folders refactor ([#12](https://github.com/slice-soft/ss-keel-core/issues/12)) ([99583e6](https://github.com/slice-soft/ss-keel-core/commit/99583e6b94662fac2da8846dbad64ecbcc5e61ca))
* wrapper ([#19](https://github.com/slice-soft/ss-keel-core/issues/19)) ([22dc1e6](https://github.com/slice-soft/ss-keel-core/commit/22dc1e6bd07bf69255a535cd642dbbef63991130))

## [0.6.0](https://github.com/slice-soft/ss-keel-core/compare/v0.5.0...v0.6.0) (2026-03-15)


### Features

* add configuration module ([b63a7ad](https://github.com/slice-soft/ss-keel-core/commit/b63a7ad0c587bdfe4b8d7f2d6f12bbc384018522))
* add contract and delete alias ([#17](https://github.com/slice-soft/ss-keel-core/issues/17)) ([c485e6e](https://github.com/slice-soft/ss-keel-core/commit/c485e6ed872df4b9878a60fcd40b42f1b798684b))
* add core framework with routing and context handling ([035bc85](https://github.com/slice-soft/ss-keel-core/commit/035bc85c85b832c2dbea0a1bc00f3a1bcd5eca58))
* add logging module ([90ba29c](https://github.com/slice-soft/ss-keel-core/commit/90ba29cd83ed707db5e5e2d3cc7f01e22a9da424))
* add OpenAPI builder and Swagger UI support ([88a93b6](https://github.com/slice-soft/ss-keel-core/commit/88a93b6a8c1c481cd91d04570ddce1a2987d8e04))
* add patch method to repository ([#23](https://github.com/slice-soft/ss-keel-core/issues/23)) ([de96d5f](https://github.com/slice-soft/ss-keel-core/commit/de96d5fe160c25a66a138301fb0699fecdf96ba4))
* add TokenSigner interface for JWT signing in auth contract ([#21](https://github.com/slice-soft/ss-keel-core/issues/21)) ([0724a9c](https://github.com/slice-soft/ss-keel-core/commit/0724a9ce04da13d25a1c6e782bf5ffc9ef132bb9))
* add validation module ([2034dba](https://github.com/slice-soft/ss-keel-core/commit/2034dba471827a11d0637d7c4e63b6f342548f1e))
* core foundation upgrade ([8544efc](https://github.com/slice-soft/ss-keel-core/commit/8544efca7df76f807c76bb3060d0be9c214defaf))
* core foundation upgrade ([#9](https://github.com/slice-soft/ss-keel-core/issues/9)) ([8612ed6](https://github.com/slice-soft/ss-keel-core/commit/8612ed6d1292b4dbc5f3e6e36790ad0c89b1cbd1))


### Bug Fixes

* core feature folders refactor ([#12](https://github.com/slice-soft/ss-keel-core/issues/12)) ([99583e6](https://github.com/slice-soft/ss-keel-core/commit/99583e6b94662fac2da8846dbad64ecbcc5e61ca))
* wrapper ([#19](https://github.com/slice-soft/ss-keel-core/issues/19)) ([22dc1e6](https://github.com/slice-soft/ss-keel-core/commit/22dc1e6bd07bf69255a535cd642dbbef63991130))

## [0.5.0](https://github.com/slice-soft/ss-keel-core/compare/v0.4.0...v0.5.0) (2026-03-15)


### Features

* add patch method to repository ([#23](https://github.com/slice-soft/ss-keel-core/issues/23)) ([de96d5f](https://github.com/slice-soft/ss-keel-core/commit/de96d5fe160c25a66a138301fb0699fecdf96ba4))

## [0.4.0](https://github.com/slice-soft/ss-keel-core/compare/v0.3.1...v0.4.0) (2026-03-15)


### Features

* add TokenSigner interface for JWT signing in auth contract ([#21](https://github.com/slice-soft/ss-keel-core/issues/21)) ([0724a9c](https://github.com/slice-soft/ss-keel-core/commit/0724a9ce04da13d25a1c6e782bf5ffc9ef132bb9))

## [0.3.1](https://github.com/slice-soft/ss-keel-core/compare/v0.3.0...v0.3.1) (2026-03-09)


### Bug Fixes

* wrapper ([#19](https://github.com/slice-soft/ss-keel-core/issues/19)) ([22dc1e6](https://github.com/slice-soft/ss-keel-core/commit/22dc1e6bd07bf69255a535cd642dbbef63991130))

## [0.3.0](https://github.com/slice-soft/ss-keel-core/compare/v0.2.1...v0.3.0) (2026-03-09)


### Features

* add contract and delete alias ([#17](https://github.com/slice-soft/ss-keel-core/issues/17)) ([c485e6e](https://github.com/slice-soft/ss-keel-core/commit/c485e6ed872df4b9878a60fcd40b42f1b798684b))

## [0.2.1](https://github.com/slice-soft/ss-keel-core/compare/v0.2.0...v0.2.1) (2026-03-04)


### Bug Fixes

* core feature folders refactor ([#12](https://github.com/slice-soft/ss-keel-core/issues/12)) ([99583e6](https://github.com/slice-soft/ss-keel-core/commit/99583e6b94662fac2da8846dbad64ecbcc5e61ca))

## [0.2.0](https://github.com/slice-soft/ss-keel-core/compare/v0.1.0...v0.2.0) (2026-02-26)


### Features

* core foundation upgrade ([8544efc](https://github.com/slice-soft/ss-keel-core/commit/8544efca7df76f807c76bb3060d0be9c214defaf))
* core foundation upgrade ([#9](https://github.com/slice-soft/ss-keel-core/issues/9)) ([8612ed6](https://github.com/slice-soft/ss-keel-core/commit/8612ed6d1292b4dbc5f3e6e36790ad0c89b1cbd1))

## 0.1.0 (2026-02-25)


### Features

* add configuration module ([b63a7ad](https://github.com/slice-soft/ss-keel-core/commit/b63a7ad0c587bdfe4b8d7f2d6f12bbc384018522))
* add core framework with routing and context handling ([035bc85](https://github.com/slice-soft/ss-keel-core/commit/035bc85c85b832c2dbea0a1bc00f3a1bcd5eca58))
* add logging module ([90ba29c](https://github.com/slice-soft/ss-keel-core/commit/90ba29cd83ed707db5e5e2d3cc7f01e22a9da424))
* add OpenAPI builder and Swagger UI support ([88a93b6](https://github.com/slice-soft/ss-keel-core/commit/88a93b6a8c1c481cd91d04570ddce1a2987d8e04))
* add validation module ([2034dba](https://github.com/slice-soft/ss-keel-core/commit/2034dba471827a11d0637d7c4e63b6f342548f1e))
