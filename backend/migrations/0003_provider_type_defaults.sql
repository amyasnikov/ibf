-- +goose Up
ALTER TABLE provider_types
    ADD COLUMN default_values JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN sync_rule JSONB CHECK (jsonb_typeof(sync_rule) = 'object');

ALTER TABLE infras
    ADD COLUMN provider_sync_data_source_id BIGINT REFERENCES data_sources(id),
    ADD COLUMN locked_by_job_id BIGINT REFERENCES jobs(id) ON DELETE SET NULL,
    DROP CONSTRAINT infras_team_id_fkey,
    ADD CONSTRAINT infras_team_id_fkey FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE RESTRICT;

ALTER TABLE providers
    ADD COLUMN managed_by_sync BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE providers
    DROP COLUMN managed_by_sync;

ALTER TABLE infras
    DROP COLUMN locked_by_job_id,
    DROP COLUMN provider_sync_data_source_id,
    DROP CONSTRAINT infras_team_id_fkey,
    ADD CONSTRAINT infras_team_id_fkey FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE;

ALTER TABLE provider_types
    DROP COLUMN sync_rule,
    DROP COLUMN default_values;
