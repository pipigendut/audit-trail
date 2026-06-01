# Release Strategy

This monorepo uses independent SDK versioning. The repository is only the source management boundary; distribution follows each ecosystem.

## Version Files

```text
sdk/go/VERSION
sdk/ruby/VERSION
```

Each file contains plain SemVer without the `v` prefix:

```text
1.2.0
```

## Changelogs

Each SDK owns its changelog:

```text
sdk/go/CHANGELOG.md
sdk/ruby/CHANGELOG.md
```

Shared schema changes are tracked separately:

```text
spec/CHANGELOG.md
```

## Git Tags

Use scoped tags per SDK.

Go SDK:

```text
sdk/go/v1.0.0
sdk/go/v1.1.0
```

Ruby SDK:

```text
ruby/v1.0.0
ruby/v1.0.1
```

Why Go uses `sdk/go/vX.Y.Z`: the Go module lives in the `sdk/go` subdirectory. Go tooling expects submodule tags to include the subdirectory prefix. This makes installs like this work reliably:

```sh
go get github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go@v1.2.0
```

If the team also wants human-friendly internal aliases, you may add `go/v1.2.0`, but do not rely on that alias for Go module resolution.

## Go Release Flow

1. Update `sdk/go/VERSION`.
2. Update `sdk/go/CHANGELOG.md`.
3. Run tests:

   ```sh
   ./scripts/test.sh
   ```

4. Preview the release tag:

   ```sh
   ./scripts/release-tag.sh go
   ```

5. Tag from repo root:

   ```sh
   VERSION="$(cat sdk/go/VERSION)"
   git tag "sdk/go/v${VERSION}"
   git push origin "sdk/go/v${VERSION}"
   ```

6. Consumers install:

   ```sh
   go get github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go@v1.2.0
   ```

## Ruby Release Flow

1. Update `sdk/ruby/VERSION`.
2. Update `sdk/ruby/CHANGELOG.md`.
3. Run tests/syntax checks:

   ```sh
   ./scripts/test.sh
   ```

4. Preview the release tag:

   ```sh
   ./scripts/release-tag.sh ruby
   ```

5. Build and push gems:

   ```sh
   cd sdk/ruby
   gem build audittrail.gemspec
   gem build audittrail-rails.gemspec
   gem push audittrail-1.2.0.gem
   gem push audittrail-rails-1.2.0.gem
   ```

6. Tag from repo root:

   ```sh
   VERSION="$(cat sdk/ruby/VERSION)"
   git tag "ruby/v${VERSION}"
   git push origin "ruby/v${VERSION}"
   ```

7. Consumers install:

   ```ruby
   gem "audittrail", "~> 1.2"
   gem "audittrail-rails", "~> 1.2"
   ```

## Breaking Changes

Breaking changes bump only the affected SDK.

Examples:

```text
Go public API break      -> bump sdk/go MAJOR
Ruby public API break    -> bump sdk/ruby MAJOR
Spec break adopted by Go -> bump sdk/go MAJOR
Spec break adopted by both SDKs -> bump both MAJOR
```

## Go Major Versions

Go v2+ requires the module path to include `/v2`.

For Go SDK v2:

```go
module github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/v2
```

Install:

```sh
go get github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/v2@v2.0.0
```

Tag:

```text
sdk/go/v2.0.0
```

Do not release Go `2.0.0` without changing the module path. That breaks Go module conventions.

## Shared Repo Version

Do not use a global repo version by default. It creates false coupling between SDKs that should release independently.

A global tag is only useful for rare source snapshots or coordinated migrations, not normal SDK distribution.
