package audit

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/diff"
	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/driver"
	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/queue"
	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/worker"
	"github.com/google/uuid"
)

type Client struct {
	queue  queue.Queue
	pool   *worker.WorkerPool
	config Config
}

func New(config Config) *Client {
	applyDefaults(&config)
	if config.Driver == nil {
		if config.DatabaseURL != "" {
			if dbDriver, err := driver.NewPostgresDriverFromDSN(config.DatabaseURL, config.LogTable); err == nil {
				config.Driver = dbDriver
			}
		}
	}
	if config.Driver == nil {
		config.Driver = driver.NewNoopDriver()
	}

	var q queue.Queue = queue.NewInMemoryQueue(config.Queue.Capacity)
	if config.RedisURL != "" {
		q = queue.NewRedisQueue(config.RedisURL, config.RedisKey, config.Queue.Capacity)
	}
	pool := worker.NewWorkerPool(q, config.Driver, worker.PoolConfig{
		NumWorkers:   config.Worker.NumWorkers,
		BatchSize:    config.Worker.BatchSize,
		PollInterval: config.Worker.PollInterval,
		RetryPolicy: worker.RetryPolicy{
			MaxAttempts: config.Worker.Retry.MaxAttempts,
			BaseDelay:   config.Worker.Retry.BaseDelay,
			MaxDelay:    config.Worker.Retry.MaxDelay,
			Multiplier:  config.Worker.Retry.Multiplier,
		},
	}, config.OnError)

	return &Client{queue: q, pool: pool, config: config}
}

func NewFromEnv() *Client {
	return New(Config{
		RedisURL:    os.Getenv("AUDITTRAIL_REDIS_URL"),
		RedisKey:    envOr("AUDITTRAIL_REDIS_KEY", "audittrail:queue"),
		DatabaseURL: os.Getenv("AUDITTRAIL_DATABASE_URL"),
		LogTable:    envOr("AUDITTRAIL_LOG_TABLE", "audit_logs"),
	})
}

func (c *Client) Start(ctx context.Context) {
	c.pool.Start(ctx)
}

func (c *Client) Close() error {
	c.pool.Stop()
	c.queue.Close()
	return c.config.Driver.Close()
}

// Core API — fully explicit, tidak ada magic
func (c *Client) Track(ctx context.Context, e Event) error {
	if e.SourceDatabase == "" {
		return errors.New("audit: source_database is required")
	}

	// 1. Extract actor dari context
	if actor := ActorFromCtx(ctx); actor != nil && e.ActorID == "" {
		e.ActorID = actor.ID
		e.ActorType = actor.Type
	}

	// 2. Extract metadata dari context (request_id, ip, dll)
	e.Metadata = mergeMetadata(e.Metadata, MetadataFromCtx(ctx))

	// 3. Normalize
	if e.ID == "" {
		e.ID = uuid.New().String()
	}
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now().UTC()
	}
	if e.UpdatedAt.IsZero() {
		e.UpdatedAt = e.CreatedAt
	}
	if len(e.FieldChanges) == 0 && (e.Before != nil || e.After != nil) {
		changes, err := diff.Diff(e.Before, e.After)
		if err != nil {
			return err
		}
		e.FieldChanges = changes
	}
	e.Before = nil
	e.After = nil

	// 4. Enqueue — non-blocking
	if err := c.queue.Enqueue(e); err != nil {
		if c.config.OnDrop != nil && (errors.Is(err, queue.ErrQueueFull) || errors.Is(err, queue.ErrQueueClosed)) {
			c.config.OnDrop(e)
		}
		return err
	}
	return nil
}

// Convenience API — mutation wrapper
func (c *Client) Mutation(
	ctx context.Context,
	cfg MutationConfig,
	fn func() error,
) error {
	resourceType := cfg.ResourceType
	if resourceType == "" {
		resourceType = cfg.Table
	}
	resourceID := cfg.ResourceID
	if resourceID == "" {
		resourceID = cfg.ID
	}
	if cfg.SourceDatabase == "" {
		return errors.New("audit: source_database is required")
	}
	if resourceType == "" {
		return errors.New("audit: resource_type is required")
	}
	if resourceID == "" {
		return errors.New("audit: resource_id is required")
	}

	// Tanpa Fetcher: jalankan fn() lalu track tanpa diff
	if cfg.Fetcher == nil {
		if err := fn(); err != nil {
			return err
		}
		return c.Track(ctx, Event{
			Action:         cfg.Action,
			ResourceType:   resourceType,
			ResourceID:     resourceID,
			SourceDatabase: cfg.SourceDatabase,
			Metadata:       cfg.ExtraMetadata,
		})
	}

	// Snapshot SEBELUM mutation
	before, _, err := cfg.Fetcher(ctx)
	if err != nil {
		return err
	}

	// Jalankan mutation — batalkan audit kalau gagal
	if err := fn(); err != nil {
		return err
	}

	// Snapshot SETELAH mutation
	_, after, err := cfg.Fetcher(ctx)
	if err != nil {
		// mutation sukses tapi fetch after gagal: audit tanpa diff
		return c.Track(ctx, Event{
			Action:         cfg.Action,
			ResourceType:   resourceType,
			ResourceID:     resourceID,
			SourceDatabase: cfg.SourceDatabase,
			Metadata:       cfg.ExtraMetadata,
		})
	}

	changes, err := diff.Diff(before, after)
	if err != nil {
		return nil
	}
	if len(changes) == 0 {
		return nil // tidak ada perubahan, tidak perlu audit
	}

	return c.Track(ctx, Event{
		Action:         cfg.Action,
		ResourceType:   resourceType,
		ResourceID:     resourceID,
		SourceDatabase: cfg.SourceDatabase,
		FieldChanges:   ChangeSet(changes),
		Metadata:       cfg.ExtraMetadata,
	})
}

var defaultClient = NewFromEnv()

func Track(ctx context.Context, e Event) error {
	return defaultClient.Track(ctx, e)
}

func Mutation(ctx context.Context, cfg MutationConfig, fn func() error) error {
	return defaultClient.Mutation(ctx, cfg, fn)
}

func Start(ctx context.Context) {
	defaultClient.Start(ctx)
}

func Shutdown() error {
	return defaultClient.Close()
}

func envOr(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
