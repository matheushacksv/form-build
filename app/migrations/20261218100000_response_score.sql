-- +goose Up
-- Lead score at submission time (see models.ComputeScore). NULL when the form has no scoring.
ALTER TABLE responses
    ADD COLUMN score int,
    ADD COLUMN score_level text CHECK (score_level IN ('cold', 'warm', 'hot'));

-- +goose Down
ALTER TABLE responses DROP COLUMN score_level, DROP COLUMN score;
