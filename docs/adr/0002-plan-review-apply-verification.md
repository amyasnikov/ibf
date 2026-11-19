# ADR 0002: Verify reviewed infrastructure plans by digest

- Status: Accepted
- Date: 2026-08-16

## Context

Users must be able to review an infrastructure plan and later apply only an equivalent plan. Review and apply are
separate River jobs and may run on different workers. InfraBuffet aims to keep workers stateless and avoid
infrastructure required only for coordinating plan artifacts.

## Decision

The review job stores the human-readable plan and a digest of a canonical, tool-specific approval representation. The
apply job creates a fresh plan, builds the same representation, and compares its digest with the reviewed digest. A
mismatch aborts the apply; a match applies the freshly created plan.

Canonicalization removes execution metadata and other values that do not represent an approved action, while retaining
meaningful configuration and resource changes. Each IaC adapter owns this conversion, so jobs remain tool-neutral and
can support Terraform, Pulumi, or other tools without storing their native plan formats.

### Terraform canonicalization

The Terraform adapter builds its approval representation from `terraform show -json` with these optimizations:

1. Exclude the plan timestamp, prior and planned state snapshots, drift, checks, and relevant-attribute diagnostics.
2. Normalize absolute local module sources while preserving logical module addresses and remote or relative sources.
3. Exclude all data resources and managed-resource changes whose only action is `no-op` or `read`.
4. Reduce managed-resource, deferred-resource, and output changes to recursive `before`/`after` deltas, removing equal
   map fields.
5. Keep actions, unknown and sensitive markers, replacement and import metadata, identities, configuration, variables,
   deferred changes, completeness, Terraform versions, and action invocations.
6. Sort resources by stable identity, preserve list order, marshal canonical JSON, and calculate its SHA-256 digest.

## Plan-Apply Protocol

The protocol consists of two API calls separated by a user review step.

### Step 1: Schedule a diff (plan)

```http
POST /scopes/{id}/calcdiff
Content-Type: application/json

{
  "block_ids": [1, 2]
}
```

`block_ids` is optional; omitting it targets all blocks. The request returns a `JobResponse` for the scheduled
`calc_diff` job. When the job completes, its output contains:

```json
{
  "format": "tf-plan",
  "has_diff": true,
  "text": "...",
  "digest": "<base64-encoded SHA-256>",
  "dirty_block_ids": [1]
}
```

The `digest` field is the SHA-256 hash of the canonical approval representation described above. The user reviews
`text` (the human-readable plan) and decides whether to proceed.

### Step 2: Schedule a verified apply

```http
POST /scopes/{id}/applyplanned
Content-Type: application/json

{
  "plan_job_id": 42
}
```

`plan_job_id` must reference a completed `calc_diff` job for the same scope. The service verifies that the plan job's
`scope_id` matches the apply target, loads that job's output, extracts `digest`, and stores it in the apply job's args.
When the apply worker runs, the adapter creates a fresh plan, recomputes the digest, and compares:

- **Match** — the freshly created plan is applied via `terraform apply`.
- **Mismatch** — the apply aborts with `ErrPlanDigestMismatch` (HTTP 422, "infrastructure changed since this diff was
  calculated; calculate a new diff before applying"). No infrastructure is modified.

### Key fields

- `block_ids` — `calcdiff` request; limits the plan to specific blocks.
- `digest` — diff job output; the canonical plan hash used for later comparison.
- `plan_job_id` — `applyplanned` request; references the reviewed diff job.
- `has_diff` — diff job output; whether any changes were detected.
- `dirty_block_ids` — diff job output; blocks with pending changes.

## Consequences

- Workers remain stateless; only a small, portable digest is persisted.
- Apply performs another plan operation and may be rejected when a meaningful value changes after review.
- Canonicalization is intentionally heuristic. Ignored provider runtime data can produce false negatives, and changes to
  the algorithm invalidate outstanding review digests. The risk of false negative is deliberately considered low.
- Native binary plans are temporary and exist only for the job that creates and applies them.

## Alternatives Considered

### Store the native plan in the job

Rejected because plan files are large, non-portable, and tool-specific. Job storage and schema would become coupled to
each supported IaC tool.

### Persist plans in shared worker storage

Rejected because shared storage adds deployment, access-control, lifecycle, and cleanup complexity contrary to the
project's operational goals.

### Route apply to the worker that produced the plan

Rejected because River cannot target a particular worker. Simulating affinity with worker-specific queues couples
routing to worker lifecycle, complicates queue management, and can leave jobs or plans stranded.
