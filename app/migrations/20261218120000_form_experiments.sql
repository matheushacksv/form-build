-- +goose Up
-- Editable version B of an A/B test: a hidden form that only exists while the test is
-- being prepared. Starting the test freezes it as a version of its parent and deletes it.
ALTER TABLE forms ADD COLUMN variant_of uuid REFERENCES forms (id) ON DELETE CASCADE;
CREATE INDEX forms_variant_of_idx ON forms (variant_of) WHERE variant_of IS NOT NULL;

-- A/B tests. Both versions live in form_versions of the same form, so responses,
-- integrations, booking and the Pixel keep working per form.
CREATE TABLE form_experiments (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    form_id uuid NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'running', 'ended')),
    -- Version B while status is draft; NULL afterwards.
    draft_form_id uuid REFERENCES forms (id) ON DELETE CASCADE,
    a_version int,
    b_version int,
    -- Share of visitors who get version B, in percent.
    split int NOT NULL DEFAULT 50 CHECK (split BETWEEN 10 AND 90),
    winner text CHECK (winner IN ('a', 'b')),
    created_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    ended_at timestamptz
);
-- One test being prepared or running per form.
CREATE UNIQUE INDEX form_experiments_open_idx ON form_experiments (form_id) WHERE status <> 'ended';
CREATE INDEX form_experiments_form_idx ON form_experiments (form_id);

-- Which test and version each visit and response belongs to; NULL outside a test.
ALTER TABLE form_events
    ADD COLUMN experiment_id uuid REFERENCES form_experiments (id) ON DELETE SET NULL,
    ADD COLUMN variant text CHECK (variant IN ('a', 'b'));
CREATE INDEX form_events_experiment_idx ON form_events (experiment_id) WHERE experiment_id IS NOT NULL;
ALTER TABLE responses
    ADD COLUMN experiment_id uuid REFERENCES form_experiments (id) ON DELETE SET NULL,
    ADD COLUMN variant text CHECK (variant IN ('a', 'b'));
CREATE INDEX responses_experiment_idx ON responses (experiment_id) WHERE experiment_id IS NOT NULL;

-- +goose Down
ALTER TABLE responses DROP COLUMN variant, DROP COLUMN experiment_id;
ALTER TABLE form_events DROP COLUMN variant, DROP COLUMN experiment_id;
DROP TABLE form_experiments;
ALTER TABLE forms DROP COLUMN variant_of;
