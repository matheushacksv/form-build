-- +goose Up
-- Responses list shows each response's integration deliveries.
CREATE INDEX integration_deliveries_response_idx ON integration_deliveries(response_id);

-- +goose Down
DROP INDEX integration_deliveries_response_idx;
