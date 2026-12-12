# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.1] - 2026-12-12

### Changed

- `WriteConfigFile` now verifies the written file by comparing bytes instead of MD5 digests; the mismatch error reads `config content mismatch after write`.

## [0.4.0] - 2026-12-12

### Removed (BREAKING)

- Environment variable access: `Env*` constants, `LoadConfigFromEnvAndMeta`, `ShouldSkip` and `NamespaceFromEnv`. The library no longer reads any environment variable; callers build `Config` themselves (go-app-kit/bootstrap now owns the `NACOS_*` lookup, with an injectable `Getenv`).

### Added

- `Meta.Apply(cfg)` copies data id, group, poll time and timeout from a meta file onto a caller-built `Config`.

### Removed

- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/` modules (they used `replace => ../..` and a placeholder `v0.0.0`); the scenarios now live in compile-checked `Example*` functions.

### Changed

- `go` directive raised to 1.27.5.
- Added `ExampleClient_Watch`.

## [0.3.1] - 2026-12-12

### Security

- `golang.org/x/net` 0.64.0 and `google.golang.org/grpc` 1.85.0, fixing seven reported vulnerabilities. The `go` directive is now 1.27.5.

## [0.3.0] - 2026-12-11

### Changed (breaking)

- Moved to `nacos-sdk-go/v2` (v2.3.6). The server must be Nacos 2.x or later and its gRPC port (`Port+1000`, or `Config.GrpcPort` / `NACOS_GRPC_PORT`) reachable. With the `https` scheme (the default) the gRPC channel uses TLS as well, so enable TLS on the server's gRPC port or set `NACOS_SCHEME=http` on a trusted network. `NewClientWithAPI` now takes the v2 `vo` types.

### Added

- `Config.GrpcPort`, `Config.TLSCAFile` and the `NACOS_GRPC_PORT` / `NACOS_TLS_CA_FILE` variables. `Close` shuts the SDK connection down.

### Fixed

- `WriteConfigFile` is now atomic (S-064): content goes to a temp file in the same directory, is fsynced, and is renamed over the target (mode 0600), then read back and compared. Readers (for example a viper watcher) no longer see an empty or torn file. The `flock` build-tagged helpers (`write_lock.go`, `write_nolock.go`) were removed. With two concurrent writers of different content the last one wins and the earlier call may report an MD5 mismatch.

### Security

- Default scheme is now `https` (S-063). `DefaultConfig().Scheme` and an empty `Config.Scheme` resolve to `https`; plaintext requires an explicit `Scheme: "http"`. `Validate` lower-cases/trims the scheme and rejects anything other than `http` / `https`.
- `LoadConfigFromEnvAndMeta` reads the new `NACOS_SCHEME` (`EnvScheme`). Unset means https. Behavior change: deployments that relied on the implicit `http` must set `NACOS_SCHEME=http` (or `Scheme: "http"`).

## [0.2.2] - 2026-11-30

### Added

- `Config.LoadCacheAtStart` (default false → SDK `NotLoadCacheAtStart`).
- `Config.OnChangeError` callback and `Client.LastWatchError` when Watch `onChange` returns an error.

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

- `Watch(ctx)` is cancellable: the listener is cancelled via `CancelListenConfig` when ctx is done.
- New `Client.Close` cancels all active listeners.
- `Download` honors ctx during retry backoff.
- Config files are always written with mode 0600 (existing files are tightened).
- Deployment env vars use the `NACOS_*` prefix only.

## [0.1.0] - 2026-11-07

### Added

- `NewClient` / `NewClientWithAPI` for config download and watch
- `LoadConfigFromEnvAndMeta`, `NamespaceFromEnv`, `ShouldSkip`, and `WriteConfigFile`
- English README, examples, and package documentation
