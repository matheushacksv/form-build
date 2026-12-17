package repository

import (
	"context"
	"form/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// responseSelect joins the version so each response reports the version number it answered.
const responseSelect = `SELECT r.id, r.form_id, r.version_id, v.version, r.answers, r.submitted_at, r.meta
	FROM responses r
	JOIN form_versions v ON v.id = r.version_id`

type ResponseRepository struct {
	pool *pgxpool.Pool
}

func NewResponseRepository(pool *pgxpool.Pool) *ResponseRepository {
	return &ResponseRepository{pool: pool}
}

func scanResponse(scan func(...any) error, x *models.Response) error {
	return scan(&x.ID, &x.FormID, &x.VersionID, &x.Version, &x.Answers, &x.SubmittedAt, &x.Meta)
}

// Create stores a response; resp.FormID, VersionID and Answers must be set.
func (r *ResponseRepository) Create(ctx context.Context, resp *models.Response) error {
	meta := resp.Meta
	if meta == nil {
		meta = map[string]string{} // column is NOT NULL
	}
	tracking := resp.Tracking
	if tracking == nil {
		tracking = map[string]string{}
	}
	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO responses (form_id, version_id, answers, meta, tracking)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, submitted_at`,
		resp.FormID, resp.VersionID, resp.Answers, meta, tracking,
	).Scan(&resp.ID, &resp.SubmittedAt)
	return mapError(err)
}

// ListByForm returns responses newest first. version 0 means all versions.
func (r *ResponseRepository) ListByForm(ctx context.Context, formID string, version, limit, offset int) ([]models.Response, error) {
	rows, err := r.pool.Query(
		ctx,
		responseSelect+`
		WHERE r.form_id = $1 AND ($2::int = 0 OR v.version = $2)
		ORDER BY r.submitted_at DESC, r.id DESC
		LIMIT $3 OFFSET $4`,
		formID, version, limit, offset,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	out := []models.Response{}
	for rows.Next() {
		var x models.Response
		if err := scanResponse(rows.Scan, &x); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *ResponseRepository) Get(ctx context.Context, formID, id string) (*models.Response, error) {
	x := &models.Response{}
	err := scanResponse(r.pool.QueryRow(ctx, responseSelect+` WHERE r.id = $1 AND r.form_id = $2`, id, formID).Scan, x)
	if err != nil {
		return nil, mapError(err)
	}
	return x, nil
}

func (r *ResponseRepository) Delete(ctx context.Context, formID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM responses WHERE id = $1 AND form_id = $2`, id, formID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
