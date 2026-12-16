package repository

import (
	"context"
	"errors"
	"form/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

const formColumns = `id, owner_id, title, description, fields, status, published_at, created_at, updated_at`

type FormRepository struct {
	pool *pgxpool.Pool
}

func NewFormRepository(pool *pgxpool.Pool) *FormRepository {
	return &FormRepository{pool: pool}
}

func (r *FormRepository) Create(ctx context.Context, f *models.Form) error {
	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO forms (owner_id, title, description, fields)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, published_at, created_at, updated_at`,
		f.OwnerID, f.Title, f.Description, f.Fields,
	).Scan(&f.ID, &f.Status, &f.PublishedAt, &f.CreatedAt, &f.UpdatedAt)
	return mapError(err)
}

// Get returns the form only if it belongs to ownerID; otherwise ErrNotFound.
func (r *FormRepository) Get(ctx context.Context, id, ownerID string) (*models.Form, error) {
	f := &models.Form{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT `+formColumns+`
		FROM forms
		WHERE id = $1 AND owner_id = $2`,
		id, ownerID,
	).Scan(scanDest(f)...)
	if err != nil {
		return nil, mapError(err)
	}
	return f, nil
}

func scanDest(f *models.Form) []any {
	return []any{&f.ID, &f.OwnerID, &f.Title, &f.Description, &f.Fields, &f.Status, &f.PublishedAt, &f.CreatedAt, &f.UpdatedAt}
}

// GetPublished returns the form only if it is published; otherwise ErrNotFound.
func (r *FormRepository) GetPublished(ctx context.Context, id string) (*models.Form, error) {
	f := &models.Form{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT `+formColumns+`
		FROM forms
		WHERE id = $1 AND status = 'published'`,
		id,
	).Scan(scanDest(f)...)
	if err != nil {
		return nil, mapError(err)
	}
	return f, nil
}

// SetStatus moves an owned form to status. Transition rules are the caller's.
func (r *FormRepository) SetStatus(ctx context.Context, id, ownerID, status string) (*models.Form, error) {
	f := &models.Form{}
	err := r.pool.QueryRow(
		ctx,
		`UPDATE forms SET
			status = $3,
			published_at = CASE WHEN $3 = 'published' THEN now() ELSE published_at END,
			updated_at = now()
		WHERE id = $1 AND owner_id = $2
		RETURNING `+formColumns,
		id, ownerID, status,
	).Scan(scanDest(f)...)
	if err != nil {
		return nil, mapError(err)
	}
	return f, nil
}

func (r *FormRepository) ListByOwner(ctx context.Context, ownerID string, limit, offset int) ([]models.FormSummary, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT id, title, description, jsonb_array_length(fields), status,
			(SELECT count(*) FROM responses WHERE form_id = forms.id), created_at, updated_at
		FROM forms
		WHERE owner_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`,
		ownerID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	forms := []models.FormSummary{}
	for rows.Next() {
		var f models.FormSummary
		if err := rows.Scan(&f.ID, &f.Title, &f.Description, &f.FieldCount, &f.Status, &f.ResponseCount, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		forms = append(forms, f)
	}
	return forms, rows.Err()
}

// Update replaces title, description and fields of a draft form owned by
// f.OwnerID. Returns ErrFormNotEditable if the form exists but is not a draft.
func (r *FormRepository) Update(ctx context.Context, f *models.Form) error {
	err := r.pool.QueryRow(
		ctx,
		`UPDATE forms SET
			title = $3,
			description = $4,
			fields = $5,
			updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND status = 'draft'
		RETURNING status, published_at, created_at, updated_at`,
		f.ID, f.OwnerID, f.Title, f.Description, f.Fields,
	).Scan(&f.Status, &f.PublishedAt, &f.CreatedAt, &f.UpdatedAt)
	err = mapError(err)
	if errors.Is(err, ErrNotFound) {
		var exists bool
		qerr := r.pool.QueryRow(
			ctx,
			`SELECT EXISTS (SELECT 1 FROM forms WHERE id = $1 AND owner_id = $2)`,
			f.ID, f.OwnerID,
		).Scan(&exists)
		if qerr == nil && exists {
			return ErrFormNotEditable
		}
	}
	return err
}

func (r *FormRepository) Delete(ctx context.Context, id, ownerID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM forms WHERE id = $1 AND owner_id = $2`, id, ownerID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
