-- +goose Up
-- Confirmation screen settings (models.Ending). '{}' is the default screen.
-- Versions snapshot it like the fields, so each response keeps the ending it saw.
ALTER TABLE forms ADD COLUMN ending jsonb NOT NULL DEFAULT '{}';
ALTER TABLE form_versions ADD COLUMN ending jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE form_versions DROP COLUMN ending;
ALTER TABLE forms DROP COLUMN ending;
