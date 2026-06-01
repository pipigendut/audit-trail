# Production Setup

## Defaults

Runtime baseline:

```text
Go:   1.22.0+
Ruby: 3.1.2+
```

Recommended initial settings:

```text
queue_capacity: 10000
worker_count: 2-4
batch_size: 50
poll_interval: 100-250ms
max_attempts: 5
base_delay: 100ms
max_delay: 10s
multiplier: 2.0
```

## Best Practices

Register shutdown hooks so workers flush the queue before process exit.

Use `OnDrop`/`on_drop` to emit metrics when the queue is full.

Use `OnError`/`on_error` to log dead-letter events after retries are exhausted.

Keep metadata small. Include request id, ip, user agent, trace id, and service name.

Redact secrets before passing snapshots into `Track` or `Mutation`.

Do not perform network or database writes on the request path. Always enqueue first.

Do not audit every low-level ORM field mutation automatically. Business actions are easier to query and reason about.

## Required Runtime Inputs

Typical production environment variables:

```bash
AUDITTRAIL_REDIS_URL=redis://redis:6379/0
AUDITTRAIL_REDIS_KEY=audittrail:queue
AUDITTRAIL_DATABASE_URL=postgres://postgres:postgres@postgres:5432/audittrail?sslmode=disable
AUDITTRAIL_LOG_TABLE=audit_logs
AUDITTRAIL_METADATA_COOKIE_KEYS=locale,timezone,session_id
```

Required database table:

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

## Future Extensions

Durable queues can be added without changing the public API:

```text
Queue interface
  InMemory
  Redis
  Kafka
```

Storage drivers can also evolve independently:

```text
Driver interface
  Postgres
  ActiveRecord
  Noop
  Recording
```

For strict durability, consider transactional outbox per service. It is more operationally complex, but avoids event loss on process crash.
