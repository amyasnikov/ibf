---
title: "Jobs, logs, and failed changes"
weight: 4
---

# Jobs and results

Jobs run background work while the browser remains available. Saving a form is usually immediate; synchronizing
files or schemas, calculating diffs, applying plans, and importing resources use jobs and require a worker.

## Workflows

| Workflow | Operation |
| --- | --- |
| `datasource_sync` | Import Git source files. |
| `provider_type_schema_sync` | Obtain a Terraform provider configuration schema. |
| `calc_diff` | Calculate proposed scope or selected-block changes. |
| `apply_planned` | Verify and apply a previously reviewed diff. |
| `calc_import` | Discover resource addresses for selected new blocks. |
| `do_import` | Import supplied resource IDs into scope state. |

Follow the job link or the workflow dialog to inspect status, logs, errors, and operation-specific results.
Closing a dialog does not cancel its job. Reopen **View active job** to continue monitoring a scope operation.

## Statuses

| Status | Meaning |
| --- | --- |
| `pending` | Scheduled and awaiting execution. |
| `running` | Worker has started execution. |
| `completed` | Work finished successfully. |
| `partially_completed` | Some operation results succeeded and others failed, as can happen during import. |
| `failed` | Work ended with an error. |
| `cancelled` | Work was cancelled. |

Read the result as well as the status. A completed diff only means a proposal was calculated; a completed schema
sync does not create resources. A failed or cancelled apply does not prove that no resources changed.

## Access and locks

Authenticated users can list job summaries. Detailed jobs and their cancellation/deletion require membership in a
job's recorded owner teams, or superuser access. Those teams are recorded when scheduling: scope jobs include the
infrastructure owner and the scope's granted team; source and provider-schema jobs use their owning team.
Changing a later scope grant does not rewrite an existing job's recorded teams.

Jobs lock the entity they operate on. A locked entity can reject conflicting edits or new jobs. Check the linked
job first; a scope locked by a pending job may simply be waiting for a worker.

## Cancellation and recovery

Cancel is available only for pending or running jobs. It requests job cancellation and releases the associated
application lock. It is not a rollback of Terraform or a guarantee that external work stopped before making changes.

For a failure or interrupted worker:

1. Read the error and logs, and check whether the worker is available.
2. If the job remains pending/running and blocks recovery, use its cancellation action.
3. Verify the external resources and retained scope state, especially after apply or import.
4. Correct the cause and start a new operation. For apply, calculate and review a fresh diff first.

Do not assume restarting a worker resumes a partially applied operation. Keep the database and scope state intact
while recovering; the [troubleshooting guide](../../administration/troubleshooting/) covers common causes.

## Deleting jobs

Only terminal jobs can be deleted. Deleting removes the job record and its associated stored details; it does not
undo a sync, import, or apply, and does not destroy infrastructure. Preserve results needed for diagnosis before
removing them. Treat logs and results as operational data that may contain sensitive information.
