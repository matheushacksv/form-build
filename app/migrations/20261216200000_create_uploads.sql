-- +goose Up
-- Files uploaded by form authors (stored in MinIO under object_key, served by GET /files/:id).
CREATE TABLE uploads (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    owner_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    object_key text NOT NULL UNIQUE,
    content_type text NOT NULL,
    size bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX uploads_owner_id_idx ON uploads (owner_id, created_at);

-- +goose Down
DROP TABLE uploads;
