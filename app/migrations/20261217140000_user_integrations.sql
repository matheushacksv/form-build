-- +goose Up
CREATE TABLE user_integrations (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('pipedrive')),
    config jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, kind)
);

INSERT INTO user_integrations (user_id, kind, config)
SELECT DISTINCT ON (f.owner_id) f.owner_id, 'pipedrive', jsonb_build_object('api_token', fi.config->>'api_token')
FROM form_integrations fi
JOIN forms f ON f.id = fi.form_id
WHERE fi.kind = 'pipedrive' AND coalesce(fi.config->>'api_token', '') <> ''
ORDER BY f.owner_id, fi.updated_at DESC;

UPDATE form_integrations
SET config = config - 'api_token', updated_at = now()
WHERE kind = 'pipedrive';

-- +goose Down
UPDATE form_integrations fi
SET config = jsonb_set(fi.config, '{api_token}', ui.config->'api_token', true)
FROM forms f
JOIN user_integrations ui ON ui.user_id = f.owner_id AND ui.kind = 'pipedrive'
WHERE fi.form_id = f.id AND fi.kind = 'pipedrive';

DROP TABLE user_integrations;
