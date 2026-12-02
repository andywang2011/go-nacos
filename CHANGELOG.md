# Changelog


## [{ver}] - 2026-11-29

### Added

- AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [Unreleased]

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
