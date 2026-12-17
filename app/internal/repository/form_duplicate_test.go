package repository

import (
	"context"
	"os"
	"testing"

	"form/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB-backed: skipped without DATABASE_URL (needs migrated schema). Cleans up after itself.
func TestDuplicate(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var owner, other string
	for i, dst := range []*string{&owner, &other} {
		email := []string{"dup-a@test.invalid", "dup-b@test.invalid"}[i]
		if err := pool.QueryRow(ctx, `INSERT INTO users (name, email, password_hash) VALUES ('t', $1, 'x') RETURNING id`, email).Scan(dst); err != nil {
			t.Skipf("cannot seed users: %v", err)
		}
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1, $2)`, owner, other) //nolint:errcheck

	repo := NewFormRepository(pool)
	src := &models.Form{
		OwnerID: owner, Title: "Original", Description: "d",
		Fields:  []models.Field{{ID: "a", Type: models.FieldShortText, Label: "A"}},
		Endings: []models.EndingVariant{},
	}
	if err := repo.Create(ctx, src); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Publish(ctx, src.ID, owner); err != nil {
		t.Fatal(err)
	}

	cp, err := repo.Duplicate(ctx, src.ID, owner)
	if err != nil {
		t.Fatal(err)
	}
	if cp.ID == src.ID || cp.Title != "Cópia de Original" || cp.Description != "d" ||
		len(cp.Fields) != 1 || cp.Status != models.FormDraft || cp.PublishedVersion != nil || cp.OwnerID != owner {
		t.Fatalf("bad copy: %+v", cp)
	}
	if _, err := repo.Duplicate(ctx, src.ID, other); err != ErrNotFound {
		t.Fatalf("other owner: %v", err)
	}
	if _, err := repo.Duplicate(ctx, "not-a-uuid", owner); err != ErrNotFound {
		t.Fatalf("bad id: %v", err)
	}
}
