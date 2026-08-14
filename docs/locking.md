# Entity job locking

Long-running workflows (data source sync, provider type schema sync, infra tenant apply/calc-diff) take an exclusive lock on the target entity so concurrent edits and conflicting jobs are rejected.

## Model

- Each lockable entity stores `locked_by_job_id` (nullable FK to `jobs`).
- API responses expose `locked_by_job` as a link to the locking job (id + workflow name).
- `EntityLockedError` reports `entity`, `entity_id`, `job_id`, and `reason` (locking job workflow). HTTP status is `409` with category `entity_locked`.

Lockable entities:

- Data sources (git sync)
- Provider types (schema sync)
- Infra tenants (apply / calc-diff workers)

## Scheduling

`joblock.Schedule` checks `LockForSchedule`, runs the job via `JobRunner.RunJob(ctx, startedByUserID, args)`, then sets `locked_by_job_id`. If the entity is already locked, the caller receives `EntityLockedError` after loading the blocking job.

For a newly created entity, no concurrent transaction can access it before commit, so creation runs the job directly and uses `joblock.SetForNew` to set the initial lock without a redundant lock check.

Workers receive the job id in context (River middleware). Handlers assert the lock is owned by that job and clear it with `ClearLockedByJobID` when finished.

## Writes vs reads

Updates/deletes that must not run during apply/sync consult `locked_by_job` and return `EntityLockedError`. Reads and delete previews are not blocked.
