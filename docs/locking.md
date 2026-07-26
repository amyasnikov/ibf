# Entity job locks

Long-running workflows (sync, schema extraction, calc diff, apply) must not overlap on the same entity. IaCinator represents that exclusion with a nullable foreign key to the active app job, not separate boolean flags or a side lock table.

## Locked entities

| Entity | Table column | API field | Typical workflows |
|--------|--------------|-----------|-------------------|
| Data source | `data_sources.locked_by_job_id` | `locked_by` (link to job) | `datasource_sync` |
| Provider type | `provider_types.locked_by_job_id` | `locked_by` | `provider_type_schema_sync` |
| Infra tenant | `infra_tenants.locked_by_job_id` | `locked_by` | `calc_diff`, `apply` |

An entity is **locked** when `locked_by_job_id` is not null. The link name on the job is the workflow string (for example `apply`).

Derived behaviour:

- Git data sources expose `syncable` when the type is not `local` and the entity is not locked.
- Provider type create/update and manual schema sync schedule work only when unlocked.
- Tenant update/delete and block mutations under a tenant are rejected while the tenant is locked.

## Job author

Every app job row has `started_by_user_id` (required). The jobs API exposes this as `started_by` (link to user). Callers that need who started a workflow should read the job, not a separate field on the lock error.

## Schedule protocol (single transaction)

Scheduling must run inside the same database transaction as the entity row lock:

1. `SELECT … FOR UPDATE` the entity row.
2. If `locked_by_job_id` is already set, load that job and return `entity_locked` (`409`) with mandatory `job_id` and `reason` (the locking job’s workflow).
3. Insert the app `jobs` row (`started_by_user_id` = caller).
4. `UPDATE` the entity: `locked_by_job_id =` new job id (claim before River can run).
5. `InsertTx` the River job on the same transaction.
6. Commit.

Concurrent schedulers serialize on `FOR UPDATE`. River work is not visible until commit, so a worker cannot start before the lock is committed.

Implementation: `joblock.AcquireForSchedule` plus `JobRunner.ScheduleInTx` on the caller’s UoW transaction (`joblock.PgxTxFromUoW`).

## Worker protocol

At worker start:

1. Read the entity; assert `locked_by_job_id` equals this worker’s app job id (`joblock.AssertOwned`). Otherwise fail fast (orphan retry, wrong job, and similar).

After work finishes (success or failure):

1. `UPDATE … SET locked_by_job_id = NULL WHERE id = $entity AND locked_by_job_id = $this_job` (`joblock.Release`) so a job never clears another job’s lock.

Infra apply/diff workers no longer use a separate tenant lock table or acquire/release at runtime; exclusion is entirely the FK plus schedule transaction.

## API: `entity_locked`

Blocked mutations return `409 Conflict`, category `entity_locked`. `extra` includes:

- `entity` / `entity_id` — which resource is locked
- `job_id` — non-null id of the locking job
- `reason` — workflow name of that job (for example `apply`, `calc_diff`, `datasource_sync`)

There is no `locked_by_user_id` on the error; use `GET /api/v1/jobs/:id` and `started_by` instead.

## Related code

- Shared helpers: `backend/internal/service/joblock/`
- Repository: `EntityJobLocker` on data source, provider type, and infra tenant repos
- Scheduling: `backend/internal/infra/worker/riverrunner_schedule.go` (`ScheduleInTx`)

Stuck-job recovery and TTL-based lock expiry are out of scope; locks are cleared when the owning job completes or fails in the worker.
