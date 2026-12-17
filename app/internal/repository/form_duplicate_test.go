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

	var a, b models.User
	for i, u := range []*models.User{&a, &b} {
		u.Name = "t"
		u.Email = []string{"dup-a@test.invalid", "dup-b@test.invalid"}[i]
		if err := NewUserRepository(pool).CreateWithCompany(ctx, u, "test"); err != nil {
			t.Fatal(err)
		}
		defer pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", u.CompanyID) //nolint:errcheck
	}
	owner := a.ID
	repo := NewFormRepository(pool)
	src := &models.Form{
		OwnerID: &owner, CompanyID: a.CompanyID, Title: "Original", Description: "d",
		Fields:  []models.Field{{ID: "a", Type: models.FieldShortText, Label: "A"}},
		Endings: []models.EndingVariant{},
	}
	if err := repo.Create(ctx, src); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Publish(ctx, src.ID, a.CompanyID); err != nil {
		t.Fatal(err)
	}

	cp, err := repo.Duplicate(ctx, src.ID, a.CompanyID, owner)
	if err != nil {
		t.Fatal(err)
	}
	if cp.ID == src.ID || cp.Title != "Cópia de Original" || cp.Description != "d" ||
		len(cp.Fields) != 1 || cp.Status != models.FormDraft || cp.PublishedVersion != nil || cp.OwnerID == nil || *cp.OwnerID != owner {
		t.Fatalf("bad copy: %+v", cp)
	}
	if _, err := repo.Duplicate(ctx, src.ID, b.CompanyID, b.ID); err != ErrNotFound {
		t.Fatalf("other owner: %v", err)
	}
	if _, err := repo.Duplicate(ctx, "not-a-uuid", a.CompanyID, owner); err != ErrNotFound {
		t.Fatalf("bad id: %v", err)
	}
}
