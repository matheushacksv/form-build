package repository

import (
	"context"
	"form/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

const responseColumns = `id, form_id, answers, submitted_at`

type ResponseRepository struct {
	pool *pgxpool.Pool
}

func NewResponseRepository(pool *pgxpool.Pool) *ResponseRepository {
	return &ResponseRepository{pool: pool}
}

func (r *ResponseRepository) Create(ctx context.Context, resp *models.Response) error {
	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO responses (form_id, answers)
		VALUES ($1, $2)
		RETURNING id, submitted_at`,
		resp.FormID, resp.Answers,
	).Scan(&resp.ID, &resp.SubmittedAt)
	return mapError(err)
}

// ListByForm returns responses newest first.
func (r *ResponseRepository) ListByForm(ctx context.Context, formID string, limit, offset int) ([]models.Response, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+responseColumns+`
		FROM responses
		WHERE form_id = $1
		ORDER BY submitted_at DESC, id DESC
		LIMIT $2 OFFSET $3`,
		formID, limit, offset,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	out := []models.Response{}
	for rows.Next() {
		var x models.Response
		if err := rows.Scan(&x.ID, &x.FormID, &x.Answers, &x.SubmittedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *ResponseRepository) Get(ctx context.Context, formID, id string) (*models.Response, error) {
	x := &models.Response{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT `+responseColumns+` FROM responses WHERE id = $1 AND form_id = $2`,
		id, formID,
	).Scan(&x.ID, &x.FormID, &x.Answers, &x.SubmittedAt)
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
