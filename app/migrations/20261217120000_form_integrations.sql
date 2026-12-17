-- +goose Up
CREATE TABLE form_integrations (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    form_id uuid NOT NULL REFERENCES forms(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('webhook','pipedrive')),
    enabled bool NOT NULL DEFAULT true,
    config jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE integration_deliveries (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    integration_id uuid NOT NULL REFERENCES form_integrations(id) ON DELETE CASCADE,
    response_id uuid REFERENCES responses(id) ON DELETE SET NULL,
    status text NOT NULL CHECK (status IN ('pending','success','failed')) DEFAULT 'pending',
    attempts int NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error text,
    last_status int,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX integration_deliveries_pending_idx ON integration_deliveries(next_attempt_at, created_at) WHERE status = 'pending';

-- +goose Down
DROP TABLE integration_deliveries;
DROP TABLE form_integrations;
