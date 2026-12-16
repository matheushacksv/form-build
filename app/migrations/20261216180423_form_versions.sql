-- +goose Up
-- Each publish freezes the form into an immutable version. forms.title/description/fields
-- become the editable working copy; responses point to the version they answered.
CREATE TABLE form_versions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    form_id uuid NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    version int NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    fields jsonb NOT NULL,
    published_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (form_id, version)
);

-- Latest published version number; NULL while the form was never published.
ALTER TABLE forms ADD COLUMN published_version int NULL;

-- Backfill: every form that was ever published gets version 1 from its current content
-- (until now published forms could not be edited, so content == what was answered).
INSERT INTO form_versions (form_id, version, title, description, fields, published_at)
SELECT id, 1, title, description, fields, COALESCE(published_at, now())
FROM forms
WHERE status <> 'draft';

UPDATE forms SET published_version = 1 WHERE status <> 'draft';

ALTER TABLE responses ADD COLUMN version_id uuid REFERENCES form_versions (id) ON DELETE CASCADE;

UPDATE responses r
SET version_id = v.id
FROM form_versions v
WHERE v.form_id = r.form_id AND v.version = 1;

ALTER TABLE responses ALTER COLUMN version_id SET NOT NULL;

CREATE INDEX responses_version_id_idx ON responses (version_id, submitted_at);

-- +goose Down
-- Note: drops version history; responses keep only form_id.
ALTER TABLE responses DROP COLUMN version_id;
ALTER TABLE forms DROP COLUMN published_version;
DROP TABLE form_versions;
