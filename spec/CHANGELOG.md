# Changelog

Shared audit event schema changes are documented here.

The spec is not distributed as a runtime package. SDKs adopt spec changes independently and bump their own versions according to SemVer impact.

## [Unreleased]

### Added

- Add required `source_database` field for logical database origin tracking.
- Add required `updated_at` timestamp field.

### Changed

- Use `from` and `to` keys for field changes.

## [0.1.0] - 2026-05-25

### Added

- Add initial audit event schema with action, resource, actor, field_changes, metadata, and timestamp fields.
