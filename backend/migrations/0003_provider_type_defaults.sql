-- +goose Up
ALTER TABLE provider_types
    ADD COLUMN default_values JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN sync_rule JSONB CHECK (jsonb_typeof(sync_rule) = 'object');

ALTER TABLE data_sources
    ADD CONSTRAINT data_sources_id_team_uniq UNIQUE (id, team_id);

-- The team key makes the sync data source belong to the infra's own team.
ALTER TABLE infras
    ADD COLUMN provider_sync_data_source_id BIGINT,
    ADD COLUMN locked_by_job_id BIGINT REFERENCES jobs(id) ON DELETE SET NULL,
    ADD CONSTRAINT infras_provider_sync_data_source_fkey FOREIGN KEY (provider_sync_data_source_id, team_id)
        REFERENCES data_sources(id, team_id);

ALTER TABLE providers
    ADD COLUMN managed_by_sync BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX providers_provider_type_id_idx
    ON providers (provider_type_id);

-- +goose Down
DROP INDEX providers_provider_type_id_idx;

ALTER TABLE providers
    DROP COLUMN managed_by_sync;

ALTER TABLE infras
    DROP CONSTRAINT infras_provider_sync_data_source_fkey,
    DROP COLUMN locked_by_job_id,
    DROP COLUMN provider_sync_data_source_id;

ALTER TABLE data_sources
    DROP CONSTRAINT data_sources_id_team_uniq;

ALTER TABLE provider_types
    DROP COLUMN sync_rule,
    DROP COLUMN default_values;
