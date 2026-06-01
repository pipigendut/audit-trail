package audit

import (
	"context"
	"log"
	"time"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/driver"
)

type Config struct {
	Driver      driver.Driver
	RedisURL    string
	RedisKey    string
	DatabaseURL string
	LogTable    string
	Queue       QueueConfig
	Worker      WorkerConfig
	OnError     func(events []Event, err error)
	OnDrop      func(event Event)
}

type QueueConfig struct {
	Capacity int
}

type WorkerConfig struct {
	NumWorkers   int
	BatchSize    int
	PollInterval time.Duration
	FlushTimeout time.Duration
	Retry        RetryConfig
}

type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Multiplier  float64
}

type MutationConfig struct {
	Action         string
	ResourceType   string
	Table          string
	ResourceID     string
	ID             string
	SourceDatabase string
	Fetcher        func(ctx context.Context) (before any, after any, err error)
	ExtraMetadata  map[string]string
}

func applyDefaults(c *Config) {
	if c.RedisKey == "" {
		c.RedisKey = "audittrail:queue"
	}
	if c.LogTable == "" {
		c.LogTable = "audit_logs"
	}
	if c.Queue.Capacity == 0 {
		c.Queue.Capacity = 10_000
	}
	if c.Worker.NumWorkers == 0 {
		c.Worker.NumWorkers = 4
	}
	if c.Worker.BatchSize == 0 {
		c.Worker.BatchSize = 50
	}
	if c.Worker.PollInterval == 0 {
		c.Worker.PollInterval = 200 * time.Millisecond
	}
	if c.Worker.FlushTimeout == 0 {
		c.Worker.FlushTimeout = 30 * time.Second
	}
	if c.Worker.Retry.MaxAttempts == 0 {
		c.Worker.Retry.MaxAttempts = 5
	}
	if c.Worker.Retry.BaseDelay == 0 {
		c.Worker.Retry.BaseDelay = 100 * time.Millisecond
	}
	if c.Worker.Retry.MaxDelay == 0 {
		c.Worker.Retry.MaxDelay = 10 * time.Second
	}
	if c.Worker.Retry.Multiplier == 0 {
		c.Worker.Retry.Multiplier = 2.0
	}
	if c.OnError == nil {
		c.OnError = defaultOnError
	}
}

func defaultOnError(events []Event, err error) {
	for _, e := range events {
		log.Printf("[audit] dead letter: action=%s resource=%s/%s err=%v",
			e.Action, e.ResourceType, e.ResourceID, err)
	}
}
