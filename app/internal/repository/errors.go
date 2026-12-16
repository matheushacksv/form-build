package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")

	// ErrFormNotEditable: the form exists for the owner but is not a draft.
	ErrFormNotEditable = errors.New("form is not a draft")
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
