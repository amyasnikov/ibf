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
the job ID through River middleware and verify that they own the lock. When the worker returns, the middleware
records the job result and clears the lock in one transaction, so a lock is held exactly while its job is active.

Provider sync holds an infra lock. Terraform jobs hold a scope lock. Both schedulers first lock the parent infra row
while checking and assigning job locks, so provider sync and Terraform jobs of one infra never run at the same time.
Terraform checks the parent and its target scope. Provider sync checks the parent and all of its scopes. Scope jobs
in separate scopes can run concurrently.

An authorized user can call `POST /jobs/{id}/cancel` to request cancellation. A queued job is cancelled, and its lock
released, in the cancellation transaction. A running job keeps its lock until its worker returns; the middleware then
marks the job cancelled and releases the lock.

Locks do not expire automatically. If recording the result fails, the application job stays pending or running. Once
River has finalized its job, a cancellation request marks the job cancelled and releases the lock. A job that River
still reports as running keeps its lock until the worker exits, or until River rescues the job and a later
cancellation request releases the lock.

Updates and deletes that conflict with apply or sync are rejected while the lock is held. Reads and delete previews are
not blocked.

## Consequences

- Lock ownership is durable, transactional, and visible through the API.
- Scheduling and worker execution share one locking mechanism across entity types.
- Workers must verify ownership. The River middleware releases the lock of every job when its worker returns.
- Cancelling a pending job releases its lock at once. A cancelled running job releases it when the worker returns.
- Users receive a precise conflict response identifying the blocking job.
