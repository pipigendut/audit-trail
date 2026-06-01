package worker

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

type RetryPolicy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Multiplier  float64
}

func (r RetryPolicy) Do(ctx context.Context, fn func() error) error {
	delay := r.BaseDelay
	for attempt := 1; attempt <= r.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		if attempt == r.MaxAttempts {
			return fmt.Errorf("audit: max retries (%d) exceeded: %w", r.MaxAttempts, err)
		}
		// full jitter untuk menghindari thundering herd
		jitter := time.Duration(rand.Int64N(int64(delay)))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay + jitter):
		}
		delay = minDuration(time.Duration(float64(delay)*r.Multiplier), r.MaxDelay)
	}
	return nil
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

