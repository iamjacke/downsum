package repository

import (
	"context"
	"database/sql"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// BrowserTabSnapshotRepository provides data access for browser tab snapshots.
type BrowserTabSnapshotRepository struct {
	db *sqlx.DB
}

// NewBrowserTabSnapshotRepository creates a new BrowserTabSnapshotRepository.
func NewBrowserTabSnapshotRepository(db *sqlx.DB) *BrowserTabSnapshotRepository {
	return &BrowserTabSnapshotRepository{db: db}
}

// UpsertLatest inserts or updates the latest browser tab snapshot for a user.
func (r *BrowserTabSnapshotRepository) UpsertLatest(ctx context.Context, snapshot *model.BrowserTabSnapshot) error {
	query := `
		INSERT INTO browser_tab_snapshots (user_id, captured_at, source, tabs_json)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT(user_id) DO UPDATE SET
			captured_at = excluded.captured_at,
			source = excluded.source,
			tabs_json = excluded.tabs_json,
			updated_at = CURRENT_TIMESTAMP
	`

	_, err := r.db.ExecContext(ctx, query,
		snapshot.UserID,
		snapshot.CapturedAt,
		snapshot.Source,
		snapshot.TabsJSON,
	)

	return err
}

// GetLatestByUserID returns the latest browser tab snapshot for the given user.
func (r *BrowserTabSnapshotRepository) GetLatestByUserID(ctx context.Context, userID int64) (*model.BrowserTabSnapshot, error) {
	var snapshot model.BrowserTabSnapshot

	query := `
		SELECT id, user_id, captured_at, source, tabs_json, created_at, updated_at
		FROM browser_tab_snapshots
		WHERE user_id = $1
		LIMIT 1
	`

	if err := r.db.GetContext(ctx, &snapshot, query, userID); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}

		return nil, err
	}

	return &snapshot, nil
}
