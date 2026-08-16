# ADR 0001: Use entity-owned job locks

- Status: Accepted
- Date: 2026-08-01

## Context

Long-running workflows, including data source sync, provider type schema sync, and infra tenant apply or diff, must not
overlap with conflicting jobs or entity changes.

## Decision

Each lockable entity stores a nullable `locked_by_job_id` foreign key to `jobs`. Lockable entities are data sources,
provider types, and infra tenants.

`joblock.Schedule` checks `LockForSchedule`, starts the job through `JobRunner`, and assigns the lock. If the entity is
already locked, the caller receives an `EntityLockedError` containing the entity, entity ID, job ID, and locking
workflow. The API exposes this as HTTP `409` and includes `locked_by_job` in entity responses.

New entities use `joblock.SetForNew` because no concurrent transaction can access them before commit. Workers receive
the job ID through River middleware, verify that they own the lock, and clear it when finished.

Updates and deletes that conflict with apply or sync are rejected while the lock is held. Reads and delete previews are
not blocked.

## Consequences

- Lock ownership is durable, transactional, and visible through the API.
- Scheduling and worker execution share one locking mechanism across entity types.
- Workers must verify ownership and release their lock on completion.
- Users receive a precise conflict response identifying the blocking job.
