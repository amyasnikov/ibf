---
title: "Upgrading Infrabuf"
weight: 6
---

# Upgrading

Treat an upgrade as an application, database-schema, and worker-tooling change. Keep web and workers on the same
application revision and preserve a restorable database backup before changing the deployment.

## Current compatibility limit

The project is currently unreleased, and schema development edits the initial migration `0001` directly. Goose
records applied migration versions; it does not rerun an already applied migration merely because its file changed.
Therefore `migrate up` alone is not a guarantee that an older development database matches a newer checkout.

Compare the revisions' migration files and accompanying changes. If an already applied migration changed, prepare
and review a data-preserving reconciliation for that database, or recreate a disposable development database.
Do not present destructive database recreation as a production upgrade procedure.

## Controlled procedure

1. Review schema, API, configuration, and Terraform/provider changes in the target revision.
2. Test that revision with a restored database copy and verify the required schema reconciliation.
3. Stop new work and let active apply/import operations finish. Record outstanding jobs and locks.
4. Stop application processes and take a final [backup](../backup/).
5. Build the new production executable with `make build-prod`; keep the previous executable and backup available.
6. Inspect and apply migrations or the reviewed reconciliation:

```sh
./dist/infrabuf migrate status
./dist/infrabuf migrate up
```

7. Start web and workers with the updated build, confirm login and job execution, and review a test-scope diff.

The combined `run` command migrates on startup unless `--no-migrate` is set. The separate `runweb` and `runworker`
commands do not migrate. In a controlled deployment, migrate once rather than treating replica startup as your
upgrade coordinator.

## Rollback and validation

A previous executable may not work with the new schema. Goose offers rollback commands, but their availability does
not prove that reversing a migration preserves application data or external infrastructure. Avoid `reset`, `redo`,
or down migrations as an unreviewed recovery shortcut.

A database restore returns stored application data to its backup point; it does not reverse Terraform/provider
operations performed afterward. Check state against actual resources before applying again.

Validate the UI, authentication, source/schema synchronization, diff/apply, and state persistence needed by your
installation. If changing Terraform or provider versions, review plans for existing scopes before accepting their
new behavior. Keep the recovery procedure specific to the revisions and workloads involved.
