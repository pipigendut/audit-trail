package queue

import (
	"sync"
	"sync/atomic"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
)

type InMemoryQueue struct {
	ch     chan event.Event
	once   sync.Once
	closed atomic.Bool
}

func NewInMemoryQueue(capacity int) *InMemoryQueue {
	return &InMemoryQueue{ch: make(chan event.Event, capacity)}
}

func (q *InMemoryQueue) Enqueue(e event.Event) error {
	if q.closed.Load() {
		return ErrQueueClosed
	}
	select {
	case q.ch <- e:
		return nil
	default:
		return ErrQueueFull
	}
}

func (q *InMemoryQueue) Dequeue(batchSize int) []event.Event {
	events := make([]event.Event, 0, batchSize)
	for i := 0; i < batchSize; i++ {
		select {
		case e, ok := <-q.ch:
			if !ok {
				return events
			}
			events = append(events, e)
		default:
			return events // ambil sebanyak yang ada, jangan tunggu
		}
	}
	return events
}

func (q *InMemoryQueue) Len() int {
	return len(q.ch)
}

func (q *InMemoryQueue) Close() {
	q.once.Do(func() {
		q.closed.Store(true)
		close(q.ch)
	})
}
