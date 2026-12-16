-- +goose Up
-- Presentation settings, snapshotted into each version like fields and ending:
--   theme    models.Theme    colors, font, radius, logo, cover
--   welcome  models.Welcome  optional screen before the first question
--   settings models.Settings layout and button texts
--   endings  []models.EndingVariant conditional confirmation screens (first match wins)
ALTER TABLE forms
    ADD COLUMN theme jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN welcome jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN settings jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN endings jsonb NOT NULL DEFAULT '[]';
ALTER TABLE form_versions
    ADD COLUMN theme jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN welcome jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN settings jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN endings jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE form_versions DROP COLUMN theme, DROP COLUMN welcome, DROP COLUMN settings, DROP COLUMN endings;
ALTER TABLE forms DROP COLUMN theme, DROP COLUMN welcome, DROP COLUMN settings, DROP COLUMN endings;
