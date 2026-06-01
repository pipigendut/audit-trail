// driver/noop.go
package driver

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
)

// NoopDriver membuang semua event tanpa menyimpan apapun.
// Gunakan di unit test yang tidak perlu assert event,
// atau di environment development supaya tidak perlu DB.
type NoopDriver struct {
	closed atomic.Bool
}

func NewNoopDriver() *NoopDriver {
	return &NoopDriver{}
}

func (d *NoopDriver) BatchSave(_ context.Context, _ []event.Event) error {
	if d.closed.Load() {
		return ErrDriverClosed
	}
	return nil
}

func (d *NoopDriver) Close() error {
	d.closed.Store(true)
	return nil
}

// ---

// RecordingDriver menyimpan semua event di memory.
// Berguna untuk assertion di integration test:
//
//	driver := audit.NewRecordingDriver()
//	client := audit.New(audit.Config{Driver: driver})
//	...lakukan operasi...
//	assert.Equal(t, "member.updated", driver.Events()[0].Action)
type RecordingDriver struct {
	mu     sync.Mutex
	events []event.Event
	closed atomic.Bool
}

func NewRecordingDriver() *RecordingDriver {
	return &RecordingDriver{}
}

func (d *RecordingDriver) BatchSave(_ context.Context, events []event.Event) error {
	if d.closed.Load() {
		return ErrDriverClosed
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = append(d.events, events...)
	return nil
}

// Events mengembalikan snapshot copy dari semua event yang sudah disimpan.
// Copy supaya caller tidak bisa mutate internal state.
func (d *RecordingDriver) Events() []event.Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := make([]event.Event, len(d.events))
	copy(cp, d.events)
	return cp
}

// EventsWhere memfilter event berdasarkan predicate — shortcut untuk test assertion.
//
//	updates := driver.EventsWhere(func(e Event) bool {
//	    return e.Action == "member.updated"
//	})
//	assert.Len(t, updates, 1)
func (d *RecordingDriver) EventsWhere(fn func(event.Event) bool) []event.Event {
	all := d.Events()
	result := make([]event.Event, 0)
	for _, e := range all {
		if fn(e) {
			result = append(result, e)
		}
	}
	return result
}

// Reset mengosongkan semua event yang tercatat.
// Panggil di t.Cleanup() atau antara sub-test.
func (d *RecordingDriver) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = d.events[:0]
}

func (d *RecordingDriver) Close() error {
	d.closed.Store(true)
	return nil
}

// ---

// ErrorDriver selalu mengembalikan error — untuk test retry behaviour.
//
//	driver := audit.NewErrorDriver(errors.New("connection refused"))
//	// verifikasi bahwa worker retry sesuai RetryPolicy
type ErrorDriver struct {
	err    error
	calls  atomic.Int64
	closed atomic.Bool
}

func NewErrorDriver(err error) *ErrorDriver {
	return &ErrorDriver{err: err}
}

func (d *ErrorDriver) BatchSave(_ context.Context, _ []event.Event) error {
	d.calls.Add(1)
	return d.err
}

// CallCount mengembalikan berapa kali BatchSave dipanggil.
// Gunakan ini untuk assert bahwa retry terjadi N kali.
func (d *ErrorDriver) CallCount() int {
	return int(d.calls.Load())
}

func (d *ErrorDriver) Close() error {
	d.closed.Store(true)
	return nil
}
