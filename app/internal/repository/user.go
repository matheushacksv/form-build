package repository

import (
	"context"
	"errors"
	"form/internal/middleware"
	"form/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const userColumns = `id, name, email, password_hash, created_at, company_id, role`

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

// Create inserts a user into u.CompanyID with u.Role (member when empty).
func insertUser(ctx context.Context, tx pgx.Tx, u *models.User) error {
	if u.Role == "" {
		u.Role = models.RoleMember
	}
	err := tx.QueryRow(
		ctx,
		`INSERT INTO users (name, email, password_hash, company_id, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`,
		u.Name, u.Email, u.PasswordHash, u.CompanyID, u.Role,
	).Scan(&u.ID, &u.CreatedAt)
	return mapError(err)
}

// CreateWithCompany creates a company named companyName and u as its admin, in one
// transaction (open signup, and the new-company command).
func (r *UserRepository) CreateWithCompany(ctx context.Context, u *models.User, companyName string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, `INSERT INTO companies (name) VALUES ($1) RETURNING id`, companyName).Scan(&u.CompanyID); err != nil {
		return mapError(err)
	}
	u.Role = models.RoleAdmin
	if err := insertUser(ctx, tx, u); err != nil {
		return err
	}
	return mapError(tx.Commit(ctx))
}

func (r *UserRepository) Get(ctx context.Context, id string) (*models.User, error) {
	u := &models.User{}
	err := r.pool.QueryRow(
		ctx,
		`SELECT `+userColumns+`
		FROM users
		WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.CompanyID, &u.Role)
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
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.CompanyID, &u.Role)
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
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.CompanyID, &u.Role)
	if err != nil {
		return nil, mapError(err)
	}
	return u, nil
}

// SessionCheck backs middleware.RequireAuth: whether the user exists, their company
// and role, and when their tokens stop being valid (zero if never).
func (r *UserRepository) SessionCheck(ctx context.Context, id string) (middleware.Session, error) {
	var after *time.Time
	var s middleware.Session
	err := r.pool.QueryRow(ctx, `SELECT tokens_valid_after, company_id, role FROM users WHERE id = $1`, id).Scan(&after, &s.CompanyID, &s.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Session{}, nil
	}
	if err != nil {
		return middleware.Session{}, err
	}
	s.Exists = true
	if after != nil {
		s.ValidAfter = *after
	}
	return s, nil
}
