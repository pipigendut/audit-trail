package audit

import (
	"context"
	"errors"
	"testing"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/driver"
	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/queue"
)

func TestTrackEnrichesAndFlushesEvent(t *testing.T) {
	recorder := driver.NewRecordingDriver()
	client := New(Config{Driver: recorder})

	ctx := WithActor(context.Background(), Actor{ID: "user-1", Type: "user"})
	ctx = WithMetadata(ctx, map[string]string{"request_id": "req-1"})

	if err := client.Track(ctx, Event{
		Action:         "member.updated",
		ResourceType:   "members",
		ResourceID:     "member-1",
		SourceDatabase: "primary",
	}); err != nil {
		t.Fatalf("Track() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	events := recorder.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].ActorID != "user-1" || events[0].ActorType != "user" {
		t.Fatalf("unexpected actor: %#v", events[0])
	}
	if events[0].Metadata["request_id"] != "req-1" {
		t.Fatalf("expected request metadata, got %#v", events[0].Metadata)
	}
	if events[0].SourceDatabase != "primary" {
		t.Fatalf("expected source database, got %q", events[0].SourceDatabase)
	}
	if events[0].ID == "" || events[0].CreatedAt.IsZero() {
		t.Fatalf("expected normalized ID and timestamp, got %#v", events[0])
	}
	if events[0].UpdatedAt.IsZero() || !events[0].UpdatedAt.Equal(events[0].CreatedAt) {
		t.Fatalf("expected updated_at to match created_at, got %#v", events[0])
	}
}

func TestMutationTracksDiffAfterSuccessfulMutation(t *testing.T) {
	recorder := driver.NewRecordingDriver()
	client := New(Config{Driver: recorder})

	call := 0
	err := client.Mutation(context.Background(), MutationConfig{
		Action:         "member.updated",
		ResourceType:   "members",
		ResourceID:     "member-1",
		SourceDatabase: "primary",
		Fetcher: func(context.Context) (any, any, error) {
			call++
			if call == 1 {
				// first call: sebelum mutation — return (before, nil, nil)
				return map[string]any{"name": "old"}, nil, nil
			}
			// second call: sesudah mutation — return (nil, after, nil)
			return nil, map[string]any{"name": "new"}, nil
		},
	}, func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("Mutation() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	events := recorder.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	change := events[0].FieldChanges["name"]
	if change.From != "old" || change.To != "new" {
		t.Fatalf("unexpected change: %#v", change)
	}
	if events[0].SourceDatabase != "primary" {
		t.Fatalf("expected source database, got %q", events[0].SourceDatabase)
	}
}

func TestTrackCallsOnDropWhenQueueIsFull(t *testing.T) {
	var dropped []Event
	client := New(Config{
		Driver: driver.NewNoopDriver(),
		Queue:  QueueConfig{Capacity: 1},
		OnDrop: func(event Event) {
			dropped = append(dropped, event)
		},
	})

	if err := client.Track(context.Background(), Event{Action: "first", SourceDatabase: "primary"}); err != nil {
		t.Fatalf("first Track() error = %v", err)
	}
	err := client.Track(context.Background(), Event{Action: "second", SourceDatabase: "primary"})
	if !errors.Is(err, queue.ErrQueueFull) {
		t.Fatalf("second Track() error = %v, want %v", err, queue.ErrQueueFull)
	}
	if len(dropped) != 1 || dropped[0].Action != "second" {
		t.Fatalf("unexpected dropped events: %#v", dropped)
	}
}

func TestTrackRequiresSourceDatabase(t *testing.T) {
	client := New(Config{Driver: driver.NewNoopDriver()})

	err := client.Track(context.Background(), Event{Action: "member.updated"})
	if err == nil || err.Error() != "audit: source_database is required" {
		t.Fatalf("Track() error = %v, want source_database required", err)
	}
}
