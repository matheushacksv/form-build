package repository

import (
	"context"
	"errors"
	"form/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UploadRepository struct {
	pool *pgxpool.Pool
}

func NewUploadRepository(pool *pgxpool.Pool) *UploadRepository {
	return &UploadRepository{pool: pool}
}

// Create stores the metadata of a file already written to storage.
func (r *UploadRepository) Create(ctx context.Context, u *models.Upload) error {
	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO uploads (owner_id, object_key, content_type, size)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`,
		u.OwnerID, u.ObjectKey, u.ContentType, u.Size,
	).Scan(&u.ID, &u.CreatedAt)
	return mapError(err)
}

// Get returns any upload by id: files are public once their id is known.
func (r *UploadRepository) Get(ctx context.Context, id string) (*models.Upload, error) {
	u := &models.Upload{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT id, owner_id, object_key, content_type, size, created_at FROM uploads WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.OwnerID, &u.ObjectKey, &u.ContentType, &u.Size, &u.CreatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return u, nil
}

// uploadIsOrphan is true for uploads older than $1 that no form working copy or
// published version mentions. It searches the JSON text so any future place that
// stores "/files/<id>" (fields, ending, ...) counts as a reference.
const uploadIsOrphan = `u.created_at < $1
	AND NOT EXISTS (SELECT 1 FROM forms f
		WHERE strpos(f.fields::text || f.ending::text || f.endings::text || f.theme::text || f.welcome::text,
			'/files/' || u.id::text) > 0)
	AND NOT EXISTS (SELECT 1 FROM form_versions v
		WHERE strpos(v.fields::text || v.ending::text || v.endings::text || v.theme::text || v.welcome::text,
			'/files/' || u.id::text) > 0)`

// ListOrphans returns up to limit unreferenced uploads created before `before`.
func (r *UploadRepository) ListOrphans(ctx context.Context, before time.Time, limit int) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id FROM uploads u WHERE `+uploadIsOrphan+` ORDER BY u.created_at LIMIT $2`,
		before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// DeleteIfOrphan deletes the upload row if it is still an orphan and calls remove
// with its object key before committing; if remove fails the row is kept so the
// next run retries. Returns false when the upload is gone or referenced again.
func (r *UploadRepository) DeleteIfOrphan(ctx context.Context, id string, before time.Time, remove func(key string) error) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	var key string
	err = tx.QueryRow(ctx,
		`DELETE FROM uploads u WHERE u.id = $2 AND `+uploadIsOrphan+` RETURNING u.object_key`,
		before, id).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := remove(key); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// ExistingKeys reports which of the object keys still have an upload row.
func (r *UploadRepository) ExistingKeys(ctx context.Context, keys []string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx, `SELECT object_key FROM uploads WHERE object_key = ANY($1)`, keys)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(found))
	for _, k := range found {
		out[k] = true
	}
	return out, nil
}

// cleanupLockID identifies the upload cleanup in pg_try_advisory_lock.
const cleanupLockID = 7_420_001

// TryCleanupLock takes a session advisory lock so only one API instance cleans at
// a time. ok is false when another instance holds it; call release when done.
func (r *UploadRepository) TryCleanupLock(ctx context.Context) (release func(), ok bool, err error) {
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return nil, false, err
	}
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, cleanupLockID).Scan(&ok); err != nil || !ok {
		conn.Release()
		return nil, false, err
	}
	return func() {
		// Background context: unlock even if the job's context was cancelled.
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, cleanupLockID)
		conn.Release()
	}, true, nil
}
