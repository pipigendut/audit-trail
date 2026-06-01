# Monorepo Structure

```text
audittrail/
  spec/
    event.schema.json
  sdk/
    go/
      VERSION
      CHANGELOG.md
      go.mod
      audit.go
      queue/
      worker/
      driver/
      gorm/
      middleware/
      examples/
    ruby/
      VERSION
      CHANGELOG.md
      audittrail.gemspec
      audittrail-rails.gemspec
      lib/
  examples/
    rails/
  docs/
  scripts/
```

`spec` is the contract shared by every SDK.

`sdk/go` is an independent Go module and can be installed with `go get`.

`sdk/ruby` contains the framework-agnostic Ruby SDK and Rails integration gem.

`examples` contains runnable framework examples that depend on SDK packages.

`docs` explains architecture, API, and production operation.

## Independent Versioning

Each SDK owns its own version file:

```text
sdk/go/VERSION
sdk/ruby/VERSION
```

Release tags are scoped by SDK. Go uses the submodule-compatible tag prefix:

```text
sdk/go/v1.0.0
ruby/v1.0.0
```

Only bump the SDK whose public API or implementation changed. Shared spec-only changes can be released by any SDK that adopts the change.
