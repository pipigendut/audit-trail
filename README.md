# Audittrail — Installation & Configuration Guide

Internal audit trail SDK monorepo for Go/Gin/GORM and Ruby on Rails.

The shared architecture is:

```text
Track()
  -> Queue (in-memory or Redis, non-blocking)
  -> Worker Pool (background goroutines/threads)
  -> Driver Save() (Postgres/ActiveRecord)
```

---

## Go SDK

### Requirements

- Go 1.22.0 or newer

### Installca

```sh
go get github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go
```

Optional GORM helper:

```go
import auditgorm "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/gorm"
```

### Environment Variables

The Go SDK can read environment variables via `audit.NewFromEnv()`.
If you prefer, you can still build `audit.Config{}` manually at startup.

```go
import (
    audit "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go"
)

func newAuditClient() *audit.Client {
    return audit.NewFromEnv()
}
```

| Config field | Env var (your convention) | Default | Description |
|---|---|---|---|
| `RedisURL` | `AUDITTRAIL_REDIS_URL` | `""` | Redis queue endpoint, e.g. `redis://localhost:6379/0` |
| `RedisKey` | `AUDITTRAIL_REDIS_KEY` | `audittrail:queue` | Redis list key used as queue |
| `DatabaseURL` | `AUDITTRAIL_DATABASE_URL` | `""` | PostgreSQL DSN used for log persistence |
| `LogTable` | `AUDITTRAIL_LOG_TABLE` | `audit_logs` | Table used to persist audit logs |
| `Driver` | — | NoopDriver | Storage backend fallback |
| `Queue.Capacity` | `AUDIT_QUEUE_CAPACITY` | `10000` | Max buffered events before drop |
| `Worker.NumWorkers` | `AUDIT_WORKER_COUNT` | `4` | Background goroutines |
| `Worker.BatchSize` | `AUDIT_BATCH_SIZE` | `50` | Events per flush |
| `Worker.PollInterval` | — | `200ms` | How often worker checks queue |
| `Worker.FlushTimeout` | — | `30s` | Graceful shutdown drain timeout |
| `Worker.Retry.MaxAttempts` | — | `5` | Total attempts including first |
| `Worker.Retry.BaseDelay` | — | `100ms` | Delay before first retry |
| `Worker.Retry.MaxDelay` | — | `10s` | Cap on exponential delay |
| `Worker.Retry.Multiplier` | — | `2.0` | Exponential growth factor |

### Example Env

```bash
export AUDITTRAIL_REDIS_URL=redis://localhost:6379/0
export AUDITTRAIL_REDIS_KEY=audittrail:queue
export AUDITTRAIL_DATABASE_URL=postgres://postgres:postgres@localhost:5432/audittrail?sslmode=disable
export AUDITTRAIL_LOG_TABLE=audit_logs
export AUDITTRAIL_METADATA_COOKIE_KEYS=locale,timezone,session_id
```

### Audit Log Table

Use a table that matches the shared event payload:

```sql
CREATE TABLE IF NOT EXISTS audit_logs (
  id TEXT PRIMARY KEY,
  action TEXT NOT NULL,
  resource_type TEXT NOT NULL,
  resource_id TEXT NOT NULL,
  source_database TEXT NOT NULL,
  actor_id TEXT NULL,
  actor_type TEXT NULL,
  field_changes JSONB NOT NULL DEFAULT '{}'::jsonb,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);
```

### Quickstart

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"

    audit "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go"
)

func main() {
    client := audit.NewFromEnv()
    client.Start(context.Background())
    defer client.Close()

    // Explicit track
    client.Track(context.Background(), audit.Event{
        Action:         "member.updated",
        ResourceType:   "member",
        ResourceID:     "123",
        SourceDatabase: "primary",
    })

    // Graceful shutdown on signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
}
```

### Gin Middleware

```go
import (
    auditgin "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/middleware"
)

r := gin.New()
r.Use(auditgin.GinMiddleware(client, auditgin.GinOptions{
    ActorExtractor: func(c *gin.Context) *audit.Actor {
        // read from your JWT/session
        return &audit.Actor{ID: c.GetString("user_id"), Type: c.GetString("user_role")}
    },
    MetadataCookieKeys: []string{"locale", "timezone", "session_id"},
    SkipPaths: []string{"/health", "/metrics"},
}))
```

---

## Ruby SDK

### Requirements

- Ruby 3.1.2 or newer
- Rails 6.1–8.x (for `audittrail-rails`)

### Install

**Rails app** — add to your `Gemfile`:

```ruby
# Full Rails integration (middleware, controller helper, Railtie)
gem "audittrail-rails", path: "path/to/sdk/ruby"

# Or when published to a gem server:
# gem "audittrail-rails", "~> 0.1"
```

**Plain Ruby** (without Rails):

```ruby
gem "audittrail", path: "path/to/sdk/ruby"
# gem "audittrail", "~> 0.1"
```

### Environment Variables

The Ruby Rails SDK reads these environment variables automatically:

| Variable | Required | Default | Description |
|---|---|---|---|
| `AUDITTRAIL_REDIS_URL` | No | `nil` | Redis queue endpoint, e.g. `redis://localhost:6379/0` |
| `AUDITTRAIL_REDIS_KEY` | No | `audittrail:queue` | Redis list key used as queue |
| `AUDITTRAIL_DATABASE_URL` | No | `nil` | Enables DB log persistence through ActiveRecord |
| `AUDITTRAIL_LOG_TABLE` | No | `audit_logs` | Table name used for audit log inserts |

If `AUDITTRAIL_REDIS_URL` is blank, the SDK falls back to an in-memory queue.
If `AUDITTRAIL_DATABASE_URL` is blank, audit logs are not persisted.
Metadata request tambahan seperti `browser` dan `device` diisi otomatis dari `user_agent`.

### Rails Configuration

Create `config/initializers/audittrail.rb`:

```ruby
Audittrail::Rails.configure do |config|
  # --- Actor resolution ---
  # Tell the SDK how to extract the current actor from a request.
  config.actor_resolver = ->(request) do
    user = request.env["warden"]&.user  # Devise example
    { id: user&.id.to_s, type: "user" } if user
  end

  # --- Optional metadata ---
  config.metadata_resolver = ->(request) do
    { service: "coinx-api", env: Rails.env }
  end

  # --- Worker tuning (optional) ---
  config.worker_count   = 2
  config.batch_size     = 50
  config.queue_capacity = 10_000

  # --- Optional overrides if you do not want ENV ---
  # config.redis_url    = ENV["AUDITTRAIL_REDIS_URL"]
  # config.database_url = ENV["AUDITTRAIL_DATABASE_URL"]
  # config.metadata_cookie_keys = %w[locale timezone session_id]

  # --- Error handling ---
  config.on_error = ->(events, err) do
    Rails.logger.error("[audit] dead letter batch err=#{err} count=#{events.size}")
  end

  config.on_drop = ->(event, err) do
    Rails.logger.warn("[audit] event dropped action=#{event[:action]} err=#{err}")
  end

  # --- Disable in test ---
  config.enabled = !Rails.env.test?
end
```

### Example Env

```bash
export AUDITTRAIL_REDIS_URL=redis://localhost:6379/0
export AUDITTRAIL_REDIS_KEY=audittrail:queue
export AUDITTRAIL_DATABASE_URL=postgres://postgres:postgres@localhost:5432/audittrail?sslmode=disable
export AUDITTRAIL_LOG_TABLE=audit_logs
export AUDITTRAIL_METADATA_COOKIE_KEYS=locale,timezone,session_id
```

### Audit Log Table

```sql
CREATE TABLE IF NOT EXISTS audit_logs (
  id TEXT PRIMARY KEY,
  action TEXT NOT NULL,
  resource_type TEXT NOT NULL,
  resource_id TEXT NOT NULL,
  source_database TEXT NOT NULL,
  actor_id TEXT NULL,
  actor_type TEXT NULL,
  field_changes JSONB NOT NULL DEFAULT '{}'::jsonb,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);
```

### Start / Stop Workers

Add to `config/application.rb` or a Railtie:

```ruby
# Start background worker threads
Audit.start

# Drain queue on shutdown
at_exit { Audit.shutdown }
```

With Puma (in `config/puma.rb`):

```ruby
on_worker_boot do
  Audit.start
end

on_worker_shutdown do
  Audit.shutdown
end
```

### Track in a Controller

The `audittrail-rails` gem includes a controller mixin automatically via Railtie:

```ruby
class MembersController < ApplicationController
  def update
    before = @member.attributes
    @member.update!(member_params)
    after  = @member.reload.attributes

    # Option A: explicit diff
    audittrail_track(
      action:          "member.updated",
      resource_type:   "member",
      resource_id:     @member.id,
      source_database: "primary"
    )

    # Option B: mutation wrapper (auto diff)
    Audit.mutation(action: "member.updated", model: @member, source_database: "primary") do
      @member.update!(member_params)
    end

    head :no_content
  end
end
```

### Plain Ruby (no Rails)

```ruby
require "audittrail"

Audit.configure do |config|
  config.enabled = true
end

Audit.start

Audit.track(
  action:          "member.updated",
  resource_type:   "member",
  resource_id:     "123",
  source_database: "primary"
)

at_exit { Audit.shutdown }
```

---

## All Environment Variables — Quick Reference

| Variable | SDK | Required | Description |
|---|---|---|---|
| `AUDITTRAIL_REDIS_URL` | Ruby, Go | No | Redis queue endpoint |
| `AUDITTRAIL_REDIS_KEY` | Ruby, Go | No | Redis list key used as queue |
| `AUDITTRAIL_DATABASE_URL` | Ruby, Go | No | PostgreSQL DSN used for log persistence |
| `AUDITTRAIL_LOG_TABLE` | Ruby, Go | No | Database table used for log persistence |
---

## Documentation

- [Architecture](docs/architecture.md)
- [Public API](docs/api.md)
- [Data model](docs/data-model.md)
- [Production setup](docs/production.md)
- [Monorepo structure](docs/monorepo.md)
- [Release strategy](docs/release.md)
- [Event schema](spec/event.schema.json)

## Versioning

SDKs are versioned independently:

```text
sdk/go/VERSION
sdk/ruby/VERSION
```

Release tags:

```text
sdk/go/vX.Y.Z
ruby/vX.Y.Z
```
