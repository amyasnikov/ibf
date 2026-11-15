# ADR 0005: Record audit entries as JSON Patch changelogs

- Status: Accepted
- Date: 2026-10-01

## Context

Users must be able to answer who changed what, when, and through which workflow. History must survive deletion of
its entity, scope, actor, and job, respect team-based visibility, and never disclose secret values.

The UI presents per-entity "changelog" pages; the API exposes the same data as audit entries.

## Decision

### Entries

Every audited request produces exactly one entry, written in the same transaction as the change or job scheduling.
An entry exists if and only if the change was committed. It contains:

- `actor`, `object`, and `context` links `{entity_type, id, name}`, plus `created_at`;
- `action`: `create`, `update`, `delete`, or `execute`;
- a `diff` for `create`/`update`/`delete`, or a `job` (`id`, `workflow`, `arguments`) for `execute`;
- reader teams, which are never exposed through the API.

The `context` decides which history shows the entry and who may read it:

- Infra, block template, provider, and provider type entries use the owning infra and its owner team.
- Scope entries use the scope itself. Block entries use the block as object and its scope as context, with the scope
  owner and consumer teams as readers.
- Data source and data file entries use the data source and its team.

Lists return metadata only by default. All three list routes accept `detail=true` to include full entries with a
per-entry `details_status`. An `available` entry includes its sanitized diff or job arguments, including valid empty
values. A `forbidden` entry retains its metadata but omits those details. Without the option, lists omit both the status
and details.

Detail access requires membership in any recorded reader team; superusers always have access. The detail endpoint and
detailed lists use the same rule. Detailed list loading fetches a page's details in the list query and retrieves a
non-superuser's team memberships once, then checks each entry in memory without per-entry SQL. Denied entries remain in
the page, so totals and pagination are unchanged.

An infra team transfer records both the previous and new owner teams as readers.

### Models covered

Explicit create, update, and delete requests are recorded for:

| Model          | Snapshot contents                                                       |
|----------------|-------------------------------------------------------------------------|
| Infra          | name, description, executable, type, dedup length, team                   |
| Infra scope    | name, infra, deduplicator, granted team, default provider                 |
| Block template | name, form fields, IaC module (data source, path), validator               |
| Provider type  | name, link, version, secret overrides                                    |
| Provider       | name, provider type, values without schema-marked secrets                 |
| Block          | name, scope, template, values without template-marked secrets, ownership  |
| Data source    | name, type, type values without secret type values                       |
| Data file      | path, checksum                                                          |

Accepted requests that schedule work produce `execute` entries with the job and actor-supplied arguments:

- planned apply and import: object and context are the scope;
- provider type schema sync: the provider type in its infra;
- data source sync: the data source.

### Data format: JSON Patch

Each model implements `Subject`, returning a plain JSON snapshot of its user-editable state without secrets.
The diff between before and after snapshots is stored as JSON Patch (RFC 6902) operations:

```json
{
  "changes": [{"op": "replace", "path": "/block/123/values/region", "old": "eu", "value": "us"}],
  "secret_changes": ["/block/123/values/token"]
}
```

The format deliberately differs from plain RFC 6902:

- Only `add`, `remove`, and `replace` are produced; never `move`, `copy`, or `test`.
- Every operation carries `old`, the replaced or removed value (`null` for `add`). `value` is `null` for `remove`.
- Paths start with `/<entity_type>/<id>`, so one patch can describe several entities.

Other rules:

- Paths use JSON Pointer escaping; `/-` appends to an array. Array operations follow application order, so removing
  several tail items yields repeated `remove` operations at the same index.
- Explicit `null` differs from an absent property: `{"a": null}` to `{}` is a `remove`; the reverse is an `add`.
- Numbers retain precision, including 64-bit integers.
- Create is one `add` at the object path with the whole snapshot as `value`; delete is one `remove` with the snapshot
  as `old`. Update lists only changed fields below the object path.
- `diff.changes` and `diff.secret_changes` are always arrays, never `null`.

The patch is computed with `github.com/wI2L/jsondiff`; the application owns the stored shape.

### Secrets

Secrets never enter the audit table as values or hashes. Snapshots exclude them; their creation, change, clearing,
or deletion is recorded as an entity-prefixed pointer in `secret_changes`. This covers block template-marked secrets,
provider schema-marked secrets, and the data source `password`. See [ADR 0003](0003-secret-handling.md).

Data file contents are treated like a secret: snapshots keep the `checksum`, and `/data_file/<id>/data` appears in
`secret_changes` when the checksum changes and always on create and delete.

### Corner cases

- **Cascade deletes share one entry.** Deleting an entity records one `delete` entry. Dependents from the delete
  preview add `remove` operations at their object paths, with only the link `{entity_type, id, name}` as `old`.
  Their history is found through this entry; they get no separate entries. Preview blockers prevent deletion and are
  not recorded. A data file has no cascade, so its entry contains one `remove`.
- **Non-editable state is excluded:** block status, scope IaC state, synced provider type schema, validator runtime
  state, and data file contents produce no patch operations.
- **System changes are not audited:** calculations, status transitions, schema syncs scheduled by provider type
  creation or version changes, files written by data source sync, and job cancellations. Users, teams, and API tokens
  are not audited either.
- **Execute entries have no diff.** They link the job and record scheduling arguments, without copying job logs,
  output, state, or plan digests.
- **Entries outlive their references.** Deleting a linked object, scope, user, or job clears the link but keeps the
  entry. `context` falls back to the most specific remaining link: infra for a block entry, team for a data file entry.
  With no link left, it has an empty `entity_type`, `id` 0, and the name captured at action time. Links show current
  names until deletion, then the captured name.
- **Context filters miss deleted entities** whose links were cleared. Their entries remain in the global list and can
  be found by `object`, `actor`, or `q`.

## Consequences

- One entry records a user action, including its cascade deletes. Old and new values can be read without joining
  current tables or replaying history.
- Diff content is not searchable: `q` covers object, actor, job, and context names only.
- Cascade-deleted objects carry only a link; their previous field values cannot be recovered from the changelog.
- Adding a model requires `Subject`, `secretHolder` if it has secrets, and a choice of context and reader teams.
  Every user-editable field must be in its snapshot or changes to it go unrecorded.
- Entries grow in the application database with every change; there is no retention policy yet.

## Alternatives considered

- **One entry per affected entity:** spreads one action across many rows without natural grouping and floods
  dependent changelogs.
- **Full before/after snapshots:** require reviewers to compare large documents and the client to implement field-level
  filtering and rendering. A patch gives changed fields directly.
- **Strict RFC 6902 without `old`:** showing "from X to Y" requires replaying earlier entries, which breaks when an
  entry is missing or the referenced object is deleted.
