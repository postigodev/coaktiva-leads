package store

import (
	"context"
	"fmt"
)

type CreateImportBatchParams struct {
	Filename string
	Source   string
	Campaign string
	DryRun   bool
}

type FinishImportBatchParams struct {
	ID           int64
	RowsTotal    int
	RowsImported int
	RowsRejected int
}

type CreateAuditEventParams struct {
	EntityType  string
	EntityID    int64
	EventType   string
	ActorType   string
	PayloadJSON string
}

func (s *Store) CreateImportBatch(ctx context.Context, params CreateImportBatchParams) (int64, error) {
	result, err := s.db.ExecContext(ctx, `
INSERT INTO import_batches (
  filename,
  source,
  campaign,
  rows_total,
  rows_imported,
  rows_rejected,
  dry_run,
  created_at
) VALUES (?, ?, ?, 0, 0, 0, ?, datetime('now'))`,
		params.Filename,
		params.Source,
		params.Campaign,
		boolToInt(params.DryRun),
	)
	if err != nil {
		return 0, fmt.Errorf("create import batch: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get import batch id: %w", err)
	}

	return id, nil
}

func (s *Store) FinishImportBatch(ctx context.Context, params FinishImportBatchParams) error {
	_, err := s.db.ExecContext(ctx, `
UPDATE import_batches
SET rows_total = ?,
    rows_imported = ?,
    rows_rejected = ?
WHERE id = ?`,
		params.RowsTotal,
		params.RowsImported,
		params.RowsRejected,
		params.ID,
	)
	if err != nil {
		return fmt.Errorf("finish import batch: %w", err)
	}

	return nil
}

func (s *Store) CreateAuditEvent(ctx context.Context, params CreateAuditEventParams) error {
	actorType := params.ActorType
	if actorType == "" {
		actorType = "system"
	}

	_, err := s.db.ExecContext(ctx, `
INSERT INTO audit_events (
  entity_type,
  entity_id,
  event_type,
  actor_type,
  payload_json,
  created_at
) VALUES (?, ?, ?, ?, ?, datetime('now'))`,
		params.EntityType,
		params.EntityID,
		params.EventType,
		actorType,
		params.PayloadJSON,
	)
	if err != nil {
		return fmt.Errorf("create audit event: %w", err)
	}

	return nil
}
