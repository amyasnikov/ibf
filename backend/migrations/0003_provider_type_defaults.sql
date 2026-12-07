-- +goose Up
ALTER TABLE provider_types
    ADD COLUMN default_values JSONB NOT NULL DEFAULT '{}'::jsonb;

-- +goose Down
ALTER TABLE provider_types
    DROP COLUMN default_values;
