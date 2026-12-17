package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"form/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
)

type Invite struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
}
type Team struct {
	Name    string        `json:"name"`
	Members []models.User `json:"members"`
	Invites []Invite      `json:"invites"`
}

func (r *UserRepository) Team(ctx context.Context, company string, admin bool) (Team, error) {
	t := Team{Members: []models.User{}, Invites: []Invite{}}
	if err := r.pool.QueryRow(ctx, "SELECT name FROM companies WHERE id=$1", company).Scan(&t.Name); err != nil {
		return t, mapError(err)
	}
	rows, err := r.pool.Query(ctx, "SELECT id,name,email,role,created_at,company_id FROM users WHERE company_id=$1 ORDER BY created_at", company)
	if err != nil {
		return t, err
	}
	t.Members, err = pgx.CollectRows(rows, pgx.RowToStructByNameLax[models.User])
	if err != nil || !admin {
		return t, err
	}
	rows, err = r.pool.Query(ctx, "SELECT id,role,expires_at FROM invites WHERE company_id=$1 AND used_at IS NULL AND expires_at>now() ORDER BY created_at DESC", company)
	if err != nil {
		return t, err
	}
	t.Invites, err = pgx.CollectRows(rows, pgx.RowToStructByName[Invite])
	return t, err
}

func inviteHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (r *UserRepository) Invite(ctx context.Context, company, creator, role string) (string, string, error) {
	token := rand.Text()
	var id string
	err := r.pool.QueryRow(ctx, `INSERT INTO invites(company_id,created_by,role,token_hash,expires_at)
        VALUES($1,$2,$3,$4,now()+interval '7 days') RETURNING id`, company, creator, role, inviteHash(token)).Scan(&id)
	return id, token, err
}

func (r *UserRepository) Revoke(ctx context.Context, company, id string) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM invites WHERE company_id=$1 AND id=$2 AND used_at IS NULL", company, id)
	return mapError(err)
}

func (r *UserRepository) PreviewInvite(ctx context.Context, token string) (string, string, error) {
	var name, role string
	err := r.pool.QueryRow(ctx, `SELECT c.name,i.role FROM invites i JOIN companies c ON c.id=i.company_id
        WHERE token_hash=$1 AND used_at IS NULL AND expires_at>now()`, inviteHash(token)).Scan(&name, &role)
	return name, role, mapError(err)
}

// Lock the invite until both the new account and its redemption are committed.
func (r *UserRepository) Accept(ctx context.Context, token string, u *models.User) error {
	return mapError(pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `SELECT id,company_id,role FROM invites WHERE token_hash=$1
            AND used_at IS NULL AND expires_at>now() FOR UPDATE`, inviteHash(token)).Scan(&id, &u.CompanyID, &u.Role); err != nil {
			return err
		}
		if err := insertUser(ctx, tx, u); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE invites SET used_at=now(),used_by=$2 WHERE id=$1", id, u.ID)
		return err
	}))
}

// Serialize removals so concurrent admins cannot leave a company without an admin.
func (r *UserRepository) Remove(ctx context.Context, company, id string) error {
	return mapError(pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM companies WHERE id=$1 FOR UPDATE", company); err != nil {
			return err
		}
		var removed string
		if err := tx.QueryRow(ctx, `DELETE FROM users WHERE company_id=$1 AND id=$2 AND
            (role='member' OR EXISTS(SELECT 1 FROM users WHERE company_id=$1 AND role='admin' AND id<>$2)) RETURNING id`, company, id).Scan(&removed); err != nil {
			return err
		}
		return nil
	}))
}

func (r *UserRepository) Rename(ctx context.Context, company, name string) error {
	_, err := r.pool.Exec(ctx, "UPDATE companies SET name=$2 WHERE id=$1", company, name)
	return err
}
