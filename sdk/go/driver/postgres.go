package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresDriver struct {
	db        *sql.DB
	tableName string
}

func NewPostgresDriver(db *sql.DB) *PostgresDriver {
	return &PostgresDriver{db: db, tableName: "audit_logs"}
}

func NewPostgresDriverFromDSN(dsn string, tableName string) (*PostgresDriver, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	return &PostgresDriver{db: db, tableName: tableName}, nil
}

func (d *PostgresDriver) BatchSave(ctx context.Context, events []event.Event) error {
	if len(events) == 0 {
		return nil
	}

	// Build bulk insert — jauh lebih efisien dari loop individual insert
	query, args := buildBulkInsert(events, d.tableName)
	_, err := d.db.ExecContext(ctx, query, args...)
	return err
}

func (d *PostgresDriver) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func buildBulkInsert(events []event.Event, tableName string) (string, []any) {
	var sb strings.Builder
	tableName = safeIdentifier(tableName)
	sb.WriteString(fmt.Sprintf(`INSERT INTO %s
        (id, action, resource_type, resource_id, source_database, actor_id, actor_type,
         field_changes, metadata, created_at, updated_at) VALUES `, tableName))

	args := make([]any, 0, len(events)*11)
	placeholders := make([]string, 0, len(events))

	for i, e := range events {
		base := i * 11
		placeholders = append(placeholders, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			base+1, base+2, base+3, base+4, base+5,
			base+6, base+7, base+8, base+9, base+10, base+11,
		))
		changesJSON, _ := json.Marshal(e.FieldChanges)
		metaJSON, _ := json.Marshal(e.Metadata)
		args = append(args,
			e.ID, e.Action, e.ResourceType, e.ResourceID,
			e.SourceDatabase, e.ActorID, e.ActorType,
			changesJSON, metaJSON, e.CreatedAt, e.UpdatedAt,
		)
	}
	sb.WriteString(strings.Join(placeholders, ","))
	return sb.String(), args
}

func safeIdentifier(name string) string {
	if name == "" {
		return "audit_logs"
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return "audit_logs"
		}
	}
	return name
}
