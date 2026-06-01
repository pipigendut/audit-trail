package worker

import (
	"context"
	"sync"
	"time"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/driver"
	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/queue"
)

type WorkerPool struct {
	queue   queue.Queue
	driver  driver.Driver
	config  PoolConfig
	onError func(events []event.Event, err error)
	wg      sync.WaitGroup
	stop    sync.Once
	stopCh  chan struct{}
}

type PoolConfig struct {
	NumWorkers   int
	BatchSize    int
	PollInterval time.Duration
	RetryPolicy  RetryPolicy
}

func NewWorkerPool(q queue.Queue, d driver.Driver, cfg PoolConfig, onError func([]event.Event, error)) *WorkerPool {
	return &WorkerPool{
		queue:   q,
		driver:  d,
		config:  cfg,
		onError: onError,
		stopCh:  make(chan struct{}),
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.config.NumWorkers; i++ {
		p.wg.Add(1)
		go p.runWorker(ctx)
	}
}

func (p *WorkerPool) runWorker(ctx context.Context) {
	defer p.wg.Done()
	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.flush(ctx) // drain sisa queue sebelum exit
			return
		case <-p.stopCh:
			p.flush(ctx)
			return
		case <-ticker.C:
			batch := p.queue.Dequeue(p.config.BatchSize)
			if len(batch) == 0 {
				continue
			}
			p.processBatch(ctx, batch)
		}
	}
}

func (p *WorkerPool) processBatch(ctx context.Context, batch []event.Event) {
	err := p.config.RetryPolicy.Do(ctx, func() error {
		return p.driver.BatchSave(ctx, batch)
	})
	if err != nil {
		// setelah max retry → kirim ke dead letter / log
		p.handleDeadLetter(batch, err)
	}
}

func (p *WorkerPool) Stop() {
	p.stop.Do(func() {
		close(p.stopCh)
	})
	p.wg.Wait()
	// Ensure any remaining items are processed even if Start was never called
	p.flush(context.Background())
}

func (p *WorkerPool) flush(ctx context.Context) {
	for {
		batch := p.queue.Dequeue(p.config.BatchSize)
		if len(batch) == 0 {
			return
		}
		p.processBatch(ctx, batch)
	}
}

func (p *WorkerPool) handleDeadLetter(batch []event.Event, err error) {
	if p.onError != nil {
		p.onError(batch, err)
	}
}
