package driver

import (
	"context"
	"errors"

	"github.com/pipigendut/audit-trail/sdk/go/event"
)

var ErrDriverClosed = errors.New("audit: driver closed")

type Driver interface {
	BatchSave(ctx context.Context, events []event.Event) error
	Close() error
}
