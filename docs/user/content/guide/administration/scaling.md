---
title: "Worker configuration and scaling"
weight: 4
---

# Scaling and workers

The web server schedules jobs; workers consume them from PostgreSQL through River. You can run the web server and
workers separately against the same database, without a separate application message broker.

## Control concurrency

`run` and `runworker` accept `--maxparallel`. The default is 100, and the value must be positive. This is the default
queue's concurrent-job limit for one worker process, shared across its workflows, not a global limit or a separate
limit for each infrastructure.

```sh
./dist/infrabuf runworker --maxparallel 4
```

Choose a value suited to Terraform memory/CPU use, provider API limits, Git operations, temporary disk space, and
database connections. Several worker processes can increase total concurrency; their limits add capacity rather
than setting a cluster-wide cap. There are no exposed per-workflow queue or pool-size CLI settings.

## Worker consistency

Every worker must have the executable paths configured on infrastructures, compatible tooling, provider-installation
access, Git access, and access to managed services. A queued job is not assigned to a worker based on which Terraform
binaries it has installed. Inconsistent replicas produce intermittent failures.

Give each worker appropriate writable temporary storage. Modules are materialized from database files and scope
state is restored into a temporary working directory, then persisted back to the database. Local caches do not
replace database backups. Separate temporary directories between worker instances to avoid sharing local cache
and checkout paths unintentionally.

The default adapter forwards only selected environment variables to Terraform. Do not assume a cloud credential or
proxy variable set on the service becomes available to Terraform; see [configuration](../configuration/).

## Web replicas and migrations

Sessions, settings, entity data, jobs, and scope states are stored in PostgreSQL. Multiple web processes must use the
same database and a consistent application build. Run migrations as a controlled deployment step, then start
`runweb` and workers; avoid relying on each replica's combined `run` startup to coordinate your upgrade procedure.

The health endpoint confirms HTTP responsiveness, not worker capacity or job completion. Monitor pending-job age,
job failures, process logs, database availability, disk use, and actual completion rates.

## Locks and interruption

Application locks serialize operations on a scope, data source, or provider type. Increasing worker concurrency
does not make conflicting jobs on one locked entity run together. Independent entities can use the available slots.

Graceful signal handling is implemented, but do not assume every interrupted external operation can be resumed or
rolled back. An application job can remain pending/running after a failure. Use manual job cancellation to release
its lock, inspect external effects and state, and calculate a fresh diff before applying again.

Ordinary workflow errors are recorded as failed without automatic workflow retry. Infrastructure failures around
queue execution can still require operational diagnosis; restarting a worker is not a substitute for reviewing a
partially completed apply. See [troubleshooting](../troubleshooting/).
