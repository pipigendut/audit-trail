package event

import "time"

// Event adalah unit tunggal audit trail.
type Event struct {
	ID             string            `json:"id"`
	Action         string            `json:"action"`
	ResourceType   string            `json:"resource_type"`
	ResourceID     string            `json:"resource_id"`
	SourceDatabase string            `json:"source_database"`
	ActorID        string            `json:"actor_id,omitempty"`
	ActorType      string            `json:"actor_type,omitempty"`
	Before         any               `json:"-"`
	After          any               `json:"-"`
	FieldChanges   ChangeSet         `json:"field_changes,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// ChangeSet memetakan nama field ke perubahannya.
type ChangeSet map[string]FieldChange

// FieldChange menyimpan nilai sebelum dan sesudah perubahan satu field.
type FieldChange struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// Actor merepresentasikan siapa yang melakukan aksi.
type Actor struct {
	ID   string
	Type string // "user", "admin", "service", dll
}
