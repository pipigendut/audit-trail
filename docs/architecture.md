# Audittrail Architecture

## Goals

The SDK is a small framework-agnostic audit pipeline:

```text
Track()
  -> Queue
  -> Worker Pool
  -> Driver Save()
```

The SDK should add minimal request latency, keep audit behavior explicit, and let every runtime provide its own persistence driver.

## Core Decisions

1. `Track` is the primary API. It accepts a business event and optional `before`/`after` snapshots.
2. `Mutation` is a convenience wrapper. It should remain explicit and should not infer every ORM change automatically.
3. The event schema is shared across languages. Implementations may use idiomatic types, but serialized events must match [event.schema.json](../spec/event.schema.json).
4. Queue is bounded and non-blocking. In-memory remains the default fallback, but Redis is available for durable cross-process buffering.
5. Worker pool runs background batch saves with retry and jitter.
6. Driver is pluggable. Go can save to SQL directly; Ruby can persist through ActiveRecord.

## Components

`Client`
: Public entry point. Normalizes events, merges context/request actor and metadata, computes diffs, and enqueues events.

`Queue`
: Non-blocking bounded queue. It protects request latency and memory use.

`WorkerPool`
: Background workers that dequeue batches and call the driver.

`RetryPolicy`
: Retries transient driver failures with exponential backoff and jitter.

`Driver`
: Persistence boundary. A driver receives already normalized event payloads.

`Diff`
: Converts two hash-like snapshots into a change set.

`source_database`
: A top-level event field for the logical database that produced the audited change. This is intentionally not hidden inside metadata because production operators often need to filter audit logs by database, shard, replica role, or tenant database.

## Tradeoffs

In-memory queue is fast and simple, but events can be lost on process crash. Redis reduces this risk by moving buffering outside the process. If audit durability becomes strict compliance data, use a durable queue or transactional outbox.

Bounded queue can drop events under pressure. That is intentional. Unbounded queues hide failure and can take down the application.

Mutation wrappers are helpful, but too much ORM magic makes audit logs surprising. The SDK should prefer explicit `action`, `resource_type`, `resource_id`, and snapshots.

Batch driver saves improve throughput, but increase time-to-persist slightly. Use small batches and short poll intervals for request-facing services.
