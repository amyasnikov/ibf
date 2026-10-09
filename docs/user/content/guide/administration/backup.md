---
title: "Backup and restore"
weight: 5
---

# Backup and recovery

PostgreSQL is the main durable store: users, teams, credentials/settings, source files, templates, block values,
jobs, and each scope's Terraform state live there. Losing state can leave real resources running without their
management records. A Git repository alone is not a complete Infrabuf backup.

## Back up

Keep database backups together with the matching application revision and deployment configuration. Protect archives
as sensitive data: they can contain provider/source credentials, secret block values, and Terraform state.

For a custom-format database archive, using an already configured private database URL:

```sh
pg_dump --dbname="$IBF_DBURL" --format=custom --file=infrabuf.dump
```

Check the command's exit status and diagnostics. `pg_dump` provides a consistent database snapshot, but that snapshot
is not an atomic snapshot of external cloud resources. For a controlled recovery point, stop new submissions, let
active apply/import jobs finish, then stop application processes before taking the final backup. Follow your
[PostgreSQL backup procedure](https://www.postgresql.org/docs/17/app-pgdump.html) for roles and other cluster objects.

Retain the process supervisor/proxy configuration, executable/tool versions, required certificates, and external
secrets alongside the recovery procedure. Worker module/provider caches are rebuildable and do not replace stored
source files or state.

## Restore into an isolated environment

1. Stop web and worker processes. Create an empty destination database with the required role and permissions.
2. Restore the archive, using a database URL for that destination:

```sh
pg_restore --dbname="$INFRABUF_RESTORE_DBURL" --exit-on-error infrabuf.dump
```

3. Start the matching application build against the restored database before considering an upgrade.
4. Inspect restored jobs and locks before starting workers. A backup may contain queued or running operations;
   starting workers can execute queued work against real provider destinations.
5. Verify users, source files, templates, blocks, and scope states. In a controlled scope, calculate a fresh diff and
   compare it with actual external resources before authorizing apply.

Use [pg_restore's reference](https://www.postgresql.org/docs/17/app-pgrestore.html) for ownership and permission options
when restoring into a different database environment. Do not restore over a live database as an improvised test.

## State and external effects

Restoring a database does not roll back resources changed after the backup. An old state can disagree with provider
reality. Reconcile deliberately; do not blindly apply every difference after restoration or discard state to make
an error disappear.

Test the full restore procedure regularly, including credentials, worker executables, and source/provider access.
A successful archive command is weaker evidence than a verified restore. For deployment changes, also read
[upgrading](../upgrading/).
