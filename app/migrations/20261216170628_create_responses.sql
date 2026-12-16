-- +goose Up
CREATE TABLE responses (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    form_id uuid NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    answers jsonb NOT NULL,
    submitted_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX responses_form_id_idx ON responses (form_id, submitted_at);

-- +goose Down
DROP TABLE responses;
