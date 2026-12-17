-- +goose Up
-- Ad-platform matching data for the Meta Conversions API (event_id, _fbp/_fbc cookies,
-- page URL, IP, user agent). Only filled when the form has a Meta Pixel. Kept out of
-- `meta` so it never shows in the dashboard nor goes out in webhooks.
ALTER TABLE responses ADD COLUMN tracking jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE responses DROP COLUMN tracking;
