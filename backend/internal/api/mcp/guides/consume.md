# Consuming a scope

Find scopes and block templates with filtered list operations. Create or patch blocks in a granted scope, then
run `scopes.calcdiff`. Omitting `block_ids` diffs the whole scope; supplying it limits the diff to those blocks.
Poll `jobs.get` until the diff job finishes and review its output. Apply only that reviewed plan with
`scopes.applyplanned` and its `plan_job_id`; apply can change or destroy real infrastructure. Poll the apply job.

To import existing resources, run `scopes.calcimport` for selected blocks, poll and inspect discovered resource
references, then pass the intended references to `scopes.doimport` and poll its job. If a scheduled action appears
lost after an interruption, inspect recent jobs and scope state before retrying. Saved filters preserve reusable
block-list queries.
