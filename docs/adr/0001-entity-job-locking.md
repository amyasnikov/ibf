# ADR 0001: Use entity-owned job locks

- Status: Accepted
- Date: 2026-08-01

## Context

Long-running workflows, including data source sync, provider type schema sync, and infra scope apply or diff, must not
overlap with conflicting jobs or entity changes.

## Decision

Each lockable entity stores a nullable `locked_by_job_id` foreign key to `jobs`. Lockable entities are data sources,
provider types, infra scopes, and infras.

`joblock.Schedule` checks `LockForSchedule`, starts the job through `JobRunner`, and assigns the lock. If the entity is
already locked, the caller receives an `EntityLockedError` containing the entity, entity ID, job ID, and locking
workflow. The API exposes this as HTTP `409` and includes `locked_by_job` in entity responses.

New entities use `joblock.SetForNew` because no concurrent transaction can access them before commit. Workers receive
the job ID through River middleware, verify that they own the lock, and clear it when finished.

Provider sync holds an infra lock. Terraform jobs hold a scope lock. Both schedulers first lock the parent infra row
while checking and assigning job locks. Terraform checks the parent and its target scope. Provider sync checks the
parent and all of its scopes. Scope jobs in separate scopes can run concurrently.

An authorized user can call `POST /jobs/{id}/cancel` to request cancellation. Queued provider sync and scope jobs
release their locks in the cancellation transaction. Running jobs keep their locks until the worker returns.
Then the worker finalizes the job and releases its lock in one transaction. Other job types release the entity lock
when the cancellation request succeeds.

Locks do not expire automatically. If worker cleanup fails, the user can request cancellation while the application
job remains pending or running. A provider sync or scope job still marked running by River retains its lock until
the worker exits or River finalizes the job and a subsequent cancellation can clear the lock.

Updates and deletes that conflict with apply or sync are rejected while the lock is held. Reads and delete previews are
not blocked.

## Consequences

- Lock ownership is durable, transactional, and visible through the API.
- Scheduling and worker execution share one locking mechanism across entity types.
- Workers must verify ownership and release their lock on completion.
- Pending or running jobs can be cancelled to manually release their entity locks.
- Users receive a precise conflict response identifying the blocking job.
