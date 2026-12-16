-- +goose Up
ALTER TABLE forms
    ADD COLUMN status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published', 'closed')),
    ADD COLUMN published_at timestamptz NULL;

-- +goose Down
ALTER TABLE forms
    DROP COLUMN published_at,
    DROP COLUMN status;
