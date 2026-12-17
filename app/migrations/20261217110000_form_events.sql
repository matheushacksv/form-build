-- +goose Up
CREATE TABLE form_events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    form_id uuid NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    session_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('view', 'start', 'step')),
    step_key text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX form_events_dedupe_idx ON form_events (form_id, session_id, kind, step_key);
CREATE INDEX form_events_form_created_idx ON form_events (form_id, created_at);

-- +goose Down
DROP TABLE form_events;
