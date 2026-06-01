# Changelog

All notable changes to the Ruby SDK are documented here.

This SDK uses independent semantic versioning. Git tags use:

```text
ruby/vX.Y.Z
```

## [Unreleased]

### Added

- Add required `source_database` event field to `Audit.track` and `Audit.mutation`.
- Add required `updated_at` event field.

### Changed

- Set Ruby SDK runtime baseline to Ruby 3.1.2.
- Use `from` and `to` keys for field changes.

## [0.1.0] - 2026-05-25

### Added

- Add framework-agnostic `Audit.track` API.
- Add `Audit.mutation` API for explicit model mutation tracking.
- Add before/after diff support.
- Add bounded in-memory queue.
- Add background worker pool.
- Add retry policy with exponential backoff and jitter.
- Add HTTP and noop drivers.
- Add Rails middleware and controller helper.
