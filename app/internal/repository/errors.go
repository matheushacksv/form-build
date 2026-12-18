package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")

	// Publish/close state errors.
	ErrFormEmpty         = errors.New("form has no fields")
	ErrNothingToPublish  = errors.New("form is already published with no changes")
	ErrInvalidState      = errors.New("invalid status transition")
	ErrExperimentRunning = errors.New("experiment_running")
	ErrVariantForm       = errors.New("variant_form")
	ErrNotPublished      = errors.New("not_published")
	ErrExperimentExists  = errors.New("experiment_exists")
	ErrNoChanges         = errors.New("no_changes")
)

// mapError converts driver errors into repository sentinel errors.
func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation (users.email)
			return ErrEmailTaken
		case "22P02": // invalid_text_representation (malformed uuid)
			return ErrNotFound
		}
	}
	return err
}
