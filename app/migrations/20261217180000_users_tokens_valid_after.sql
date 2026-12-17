-- +goose Up
-- Sessions last weeks and renew themselves; changing the password ends the older ones:
-- tokens issued before this moment are rejected.
ALTER TABLE users ADD COLUMN tokens_valid_after timestamptz;

-- +goose Down
ALTER TABLE users DROP COLUMN tokens_valid_after;
