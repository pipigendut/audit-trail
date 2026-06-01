# Changelog

All notable changes to the Go SDK are documented here.

This SDK uses independent semantic versioning. Git tags use the Go submodule-compatible format:

```text
sdk/go/vX.Y.Z
```

## [Unreleased]

### Added

- Add required `source_database` event field for logical database origin tracking.
- Add required `updated_at` event field.

### Changed

- Set Go SDK runtime baseline to Go 1.22.0.
- Use `from` and `to` keys for field changes.

## [0.1.1] - 2026-05-26

### Fixed

- Fix `go.mod` directive from non-existent `go 1.25.0` to `go 1.22.0`.
- Fix `worker/retry.go`: replace deprecated `math/rand` with `math/rand/v2`; replace `Int63n` with `Int64N`.
- Fix `worker/pool.go`: remove redundant `flush()` call after `wg.Wait()` in `Stop()` to eliminate potential data race.
- Fix `audit.go` `Mutation()`: `Fetcher` is now called twice — once before `fn()` to capture the before-snapshot, and once after to capture the after-snapshot. Previously the before-snapshot was never captured.
- Fix `audit.go` `defaultClient`: initialise with `NoopDriver` instead of nil driver to prevent panic on package-level default usage.
- Fix `examples/main.go`: add required `source_database` field and handle `Track()` error instead of silently ignoring it.
- Fix `audit_test.go`: update `TestMutationTracksDiffAfterSuccessfulMutation` to match the corrected two-call `Fetcher` contract.

## [0.1.0] - 2026-05-25

### Added

- Add explicit `Track` API with before/after diff support.
- Add mutation wrapper API.
- Add bounded in-memory queue.
- Add worker pool with graceful shutdown.
- Add retry policy with exponential backoff and jitter.
- Add pluggable drivers.
- Add Gin middleware.
- Add optional GORM helper package.
