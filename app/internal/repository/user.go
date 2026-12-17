package repository

import (
	"context"
	"errors"
	"form/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const userColumns = `id, name, email, password_hash, created_at`

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// UserUpdate holds optional fields; nil means "keep current value".
type UserUpdate struct {
	Name         *string
	Email        *string
	PasswordHash *string
}

func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`,
		u.Name, u.Email, u.PasswordHash,
	).Scan(&u.ID, &u.CreatedAt)
	return mapError(err)
}

func (r *UserRepository) Get(ctx context.Context, id string) (*models.User, error) {
	u := &models.User{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT `+userColumns+`
		FROM users
		WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	u := &models.User{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT `+userColumns+`
		FROM users
		WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return u, nil
}

func (r *UserRepository) Update(ctx context.Context, id string, upd UserUpdate) (*models.User, error) {
	u := &models.User{}
	err := r.pool.QueryRow(
		ctx,
		`UPDATE users SET
			name = COALESCE($2, name),
			email = COALESCE($3, email),
			password_hash = COALESCE($4, password_hash),
			-- A new password ends every older session (see middleware.RequireAuth).
			tokens_valid_after = CASE WHEN $4::text IS NULL THEN tokens_valid_after
				ELSE date_trunc('second', now()) END
		WHERE id = $1
		RETURNING `+userColumns,
		id, upd.Name, upd.Email, upd.PasswordHash,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return u, nil
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SessionCheck backs middleware.RequireAuth: when tokens stop being valid (zero if
// never) and whether the user exists.
func (r *UserRepository) SessionCheck(ctx context.Context, id string) (time.Time, bool, error) {
	var after *time.Time
	err := r.pool.QueryRow(ctx, `SELECT tokens_valid_after FROM users WHERE id = $1`, id).Scan(&after)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	if after == nil {
		return time.Time{}, true, nil
	}
	return *after, true, nil
}
