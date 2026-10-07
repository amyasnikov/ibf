# ADR 0001: Use entity-owned job locks

- Status: Accepted
- Date: 2026-08-01

## Context

Long-running workflows, including data source sync, provider type schema sync, and infra scope apply or diff, must not
overlap with conflicting jobs or entity changes.

## Decision

Each lockable entity stores a nullable `locked_by_job_id` foreign key to `jobs`. Lockable entities are data sources,
provider types, and infra scopes.

`joblock.Schedule` checks `LockForSchedule`, starts the job through `JobRunner`, and assigns the lock. If the entity is
already locked, the caller receives an `EntityLockedError` containing the entity, entity ID, job ID, and locking
workflow. The API exposes this as HTTP `409` and includes `locked_by_job` in entity responses.

New entities use `joblock.SetForNew` because no concurrent transaction can access them before commit. Workers receive
the job ID through River middleware, verify that they own the lock, and clear it when finished.

Job cancellation is the manual lock release mechanism for pending or running jobs. An authorized user can call
`POST /jobs/{id}/cancel` to cancel the blocking job and clear the entity lock owned by that job.

Locks do not expire automatically. If a job gets stuck or worker cleanup fails after a timeout, shutdown, or crash,
the user can cancel the blocking job while it remains pending or running to release its lock.

Updates and deletes that conflict with apply or sync are rejected while the lock is held. Reads and delete previews are
not blocked.

## Consequences

- Lock ownership is durable, transactional, and visible through the API.
- Scheduling and worker execution share one locking mechanism across entity types.
- Workers must verify ownership and release their lock on completion.
- Pending or running jobs can be cancelled to manually release their entity locks.
- Users receive a precise conflict response identifying the blocking job.
