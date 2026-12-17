-- +goose Up
ALTER TABLE form_integrations ADD COLUMN rr_cursor bigint NOT NULL DEFAULT 0;
ALTER TABLE integration_deliveries ADD COLUMN assigned_owner_id bigint NULL;

-- +goose Down
ALTER TABLE integration_deliveries DROP COLUMN assigned_owner_id;
ALTER TABLE form_integrations DROP COLUMN rr_cursor;
