-- +goose Up
-- Meta Ads (Pixel + Conversions API) joins the per-form integrations.
ALTER TABLE form_integrations DROP CONSTRAINT form_integrations_kind_check;
ALTER TABLE form_integrations ADD CONSTRAINT form_integrations_kind_check CHECK (kind IN ('webhook','pipedrive','meta'));

-- +goose Down
DELETE FROM form_integrations WHERE kind = 'meta';
ALTER TABLE form_integrations DROP CONSTRAINT form_integrations_kind_check;
ALTER TABLE form_integrations ADD CONSTRAINT form_integrations_kind_check CHECK (kind IN ('webhook','pipedrive'));
