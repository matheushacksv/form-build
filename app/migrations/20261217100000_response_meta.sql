-- +goose Up
ALTER TABLE responses ADD COLUMN meta jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE responses DROP COLUMN meta;
