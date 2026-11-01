---
title: "Jobs and results"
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

## Job owners

Every job has owners: the teams that can see and manage it. The owner teams are recorded when the job is scheduled.
Scope jobs are owned by the infrastructure owner team and the team granted access to the scope. Source and
provider-schema jobs are owned by the team that owns the source or provider. Changing a scope's access later does
not change the owners of existing jobs.

Any authenticated user can see job summaries in the list. Only current members of an owner team, and superusers,
can open job details, cancel the job, or delete it.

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

Only terminal jobs can be deleted. Deleting removes the job record and its associated stored details.
