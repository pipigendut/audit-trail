package queue

import (
	"errors"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
)

var (
	ErrQueueClosed = errors.New("audit: queue closed")
	ErrQueueFull   = errors.New("audit: queue full")
)

type Queue interface {
	Enqueue(event event.Event) error // non-blocking, returns error jika full
	Dequeue(batch int) []event.Event
	Len() int
	Close()
}
