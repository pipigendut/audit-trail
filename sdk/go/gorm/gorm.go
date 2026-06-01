package gorm

import (
	"context"
	"fmt"

	audit "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go"
	"gorm.io/gorm"
)

type SnapshotFunc func(ctx context.Context, db *gorm.DB, table string, id any) (map[string]any, error)

type MutationConfig struct {
	Action         string
	ResourceType   string
	Table          string
	ID             any
	SourceDatabase string
	Metadata       map[string]string
	Snapshot       SnapshotFunc
}

func Mutation(ctx context.Context, client *audit.Client, db *gorm.DB, cfg MutationConfig, fn func(tx *gorm.DB) error) error {
	snapshot := cfg.Snapshot
	if snapshot == nil {
		snapshot = SnapshotByID
	}

	before, err := snapshot(ctx, db, cfg.Table, cfg.ID)
	if err != nil {
		return err
	}

	if err := db.WithContext(ctx).Transaction(fn); err != nil {
		return err
	}

	after, err := snapshot(ctx, db, cfg.Table, cfg.ID)
	if err != nil {
		return client.Track(ctx, audit.Event{
			Action:         cfg.Action,
			ResourceType:   resourceType(cfg),
			ResourceID:     fmt.Sprint(cfg.ID),
			SourceDatabase: cfg.SourceDatabase,
			Metadata:       cfg.Metadata,
		})
	}

	return client.Track(ctx, audit.Event{
		Action:         cfg.Action,
		ResourceType:   resourceType(cfg),
		ResourceID:     fmt.Sprint(cfg.ID),
		SourceDatabase: cfg.SourceDatabase,
		Before:         before,
		After:          after,
		Metadata:       cfg.Metadata,
	})
}

func SnapshotByID(ctx context.Context, db *gorm.DB, table string, id any) (map[string]any, error) {
	row := map[string]any{}
	if err := db.WithContext(ctx).Table(table).Where("id = ?", id).Take(&row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func resourceType(cfg MutationConfig) string {
	if cfg.ResourceType != "" {
		return cfg.ResourceType
	}
	return cfg.Table
}
