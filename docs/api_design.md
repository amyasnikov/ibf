# API Design

## LDAP settings

`GET /api/v1/settings` and `PATCH /api/v1/settings` are restricted to superusers. Updates recursively merge supplied
fields with stored settings. Omitted fields, including the bind password, retain their stored values.
Explicit false and empty-string values are applied, and the merged settings are validated before saving.
The LDAP bind password is accepted on update but is never returned by the API.

LDAP team sync silently skips new groups whose generated short name is already taken, including collisions within
the same sync. Login continues without membership in the skipped group. Existing teams are matched by external identity.

Base path: `/api/v1`

OpenAPI spec: `/api/v1/swagger/openapi.json`
Swagger UI: `/api/v1/swagger/index.html`

## Conventions

- All entity paths use plural, lowercase, concatenated names
- One path contains at most one ID
- Top-level entities: `GET /api/v1/<entities>` for listing
- Dependent entities: `GET /api/v1/<parent>/:id/<children>` for listing within parent context
- Individual entity: `GET`, `PATCH`, `DELETE` on `/api/v1/<entities>/:id`
- Create: `POST` to the same path as the list endpoint
- Delete preview: `GET /api/v1/<entities>/:id/delete-preview`, except users, files, and saved filters.
  These types have no deletion impacts; existence, permissions, and validation are checked on `DELETE`.
- Custom actions: `POST /api/v1/<entities>/:id/<action>`
- Relation fields use the relation name without an `_id` suffix. Write payloads pass IDs directly
  (for example, `"team": 10`), while read payloads and create responses expose relation links
  (for example, `"team": {"id": 10, "name": "TST"}`).
- List responses are summaries. Use the entity detail route for job output and logs, data source
  type values, provider values, provider-type schemas, block values, template form fields and
  validator context, scope state, and infra descriptions. Job arguments, infra executable and
  configuration fields, and user team memberships remain available in list responses.
- Request binding, domain validation, and duplicate-value errors use the `validation` category and
  return JSON request paths in `extra.field_errors[].field_name`.


## Audit history

Audit history records explicit block create/update/delete and accepted manual planned-apply/import requests.
Each workflow request produces one entry linked to its job, including requests that target the whole scope.
Completion, failure, and retries remain in job history. Related blocks deleted by an explicit block deletion appear
in that deletion entry. Other entity changes, calculation workflows, cancellation, worker changes, and block deletions
caused by deleting a parent scope, template, or infra are not audited.

```
GET /api/v1/scopes/:id/auditentries   # scope consumer or infra owner; superusers bypass
GET /api/v1/auditentries              # superusers only
GET /api/v1/auditentries/:id          # membership in a recorded reader team; superusers bypass; includes diff
```

Entries contain `id`, `created_at`, `actor`, `object`, `context`, `action`, `diff`, and a nullable
`job` link. Lists omit `diff`.
Object/context links have `entity_type`, `id`, and `name`; names are captured when the action occurs.
Block entries use the block as their object and its scope as context. Workflow entries use the scope as their object,
the infra as context, action `execute`, and job name `apply_planned` or `do_import`.
The job link preserves its captured name, including after the job is deleted.

Lists use `{total, last_page, items}` and contain metadata only. They accept `page`, `size`, `q`, `sort`, `object_type`,
`object`, `context_type`, `context`, `actor`, `action`, `workflow`, and `job`.
The `workflow` filter matches the job name. Search covers object/context/actor and job names, never diff content.
Sortable fields are `id` and `created_at`, with `-` for descending order; the default is `created_at DESC`.
The scope route always limits results to that scope, including entries for deleted blocks.
It matches `context_type=infra_scope` and `context_id` equal to the scope ID. Workflow entries have infra context
and are available through the global list.
Scope access uses the same permission lookup as the scope's block list, without a separate existence check.
Regular users receive 404 for a missing scope; superusers can list retained entries after scope deletion.

Detail responses add `diff` with `changes` and `secret_changes`, both always arrays.
`changes` contains JSON Patch operations extended with an `old` value for audit display:

```json
{
  "changes": [{"op": "replace", "path": "/block/123/values/region", "old": "eu", "value": "us"}],
  "secret_changes": ["/block/123/values/token"]
}
```

Only `add`, `remove`, and `replace` operations are emitted, in application order.
Every operation includes both `old` and `value`. Add uses `old: null`; remove uses `value: null`.
Both fields accept arbitrary JSON, including objects, arrays, scalars, and explicit `null`.
The operation distinguishes an absent property from a property whose value is `null`.
Paths use JSON Pointer escaping. Arrays use indexed differences, including `/-` for appends.

Patches compare name, scope/template links, and sanitized values; unchanged fields are omitted.
Block status is system-managed and excluded from patches.
Creation produces exactly one `add` at `/<entity_type>/<id>`, with the sanitized object in `value` and `old: null`.
Deletion produces exactly one `remove` at the same path, with the sanitized object in `old` and `value: null`.
Updates produce field-level changes below that object path, such as `/block/123/name` or `/block/123/values/region`.
Deletion also includes a `remove` operation for each related object in the delete preview's cascade section.
Its path is `/<entity_type>/<id>`, `old` contains `{entity_type, id, name}`, and `value` is `null`.
These operations include transitive dependencies and contain only object links; blockers are excluded.
Related deletions share the target's audit entry.
Template-marked secrets are removed before comparison. `secret_changes` contains entity-prefixed secret paths,
without values or hashes. Omitted secrets are preserved and do not produce a change marker.

Workflow entries have empty `changes` and `secret_changes` arrays and a `parameters` object containing plan job
and block IDs for apply, or import resource names/IDs for import.
Job output, logs, state, and plan digests are excluded.
Block entries omit `parameters`. Lists expose none of these diff fields and never search their contents.

Writes and scheduling commit atomically with audit entries. Audit history survives deletion of referenced objects,
scopes, users, and jobs. Captured reader teams are stored internally as an `owner_teams` array and omitted from the API.
Detail access requires current membership in any recorded reader team; superusers bypass this check.
Existing development databases need a fresh initial migration to pick up the audit table schema.

## Auth

```
POST   /api/v1/login                              # login
POST   /api/v1/logout                             # logout
```


## API tokens

Protected endpoints accept either a session cookie or `Authorization: Bearer <token>`.
An explicitly supplied invalid authorization header returns `401`, even with a valid session cookie.
Tokens inherit the owner's current permissions. Browser authentication continues to use sessions.

Creating tokens accepts session or bearer authentication and creates a token for the current user.
Supply `name`, optional `read_only` (defaults to `false`), and optional
`expires_at`; omitted or null expiry means the token never expires. The credential has the format
`ibf_<positive integer ID>.<base64url secret>` and is returned only once, in the create response's `token` field.
Only the secret hash is stored.

Metadata includes `id`, `name`, `user: {id, name}`, `read_only`, `expires_at`, and `created_at`.
Read-only bearer tokens receive `403` for protected `POST`, `PATCH`, `PUT`, and `DELETE` requests, even for superusers.
This includes token creation and revocation. Session authentication retains the owner's normal permissions.
Ordinary users can list, read, and delete their own tokens; superusers can list, read, and delete all tokens.
Listing uses the standard `{total, last_page, items}` response and accepts
`page`, `size`, `q`, `name`, `user`, `mine`, `read_only`, and `sort`.
`read_only=true` selects read-only tokens; `read_only=false` selects writable tokens. Omission selects both.
The `user` parameter filters by owner ID within the caller's visible tokens.
`mine=true` limits results to the caller's own tokens, including for superusers.
`mine=false` or omitting `mine` adds no filter. `mine` and `user` filters combine when both are supplied.
Sortable fields are `id`, `name`, `created_at`, and `expires_at`, with `-` for descending order.
Tokens are ordered by creation time descending by default. Deletion immediately revokes authentication;
deleting the owner also deletes their tokens.

```
POST   /api/v1/apitokens                          # create token (201)
GET    /api/v1/apitokens                          # list visible token metadata
GET    /api/v1/apitokens/:id                      # read token metadata
DELETE /api/v1/apitokens/:id                      # revoke token (204)
```

## Users

Superuser-only for create/update/delete. List is public. Team membership is managed through this API.

```
GET    /api/v1/users                              # list all users
POST   /api/v1/users                              # create user
GET    /api/v1/users/me                           # read current user
GET    /api/v1/users/:id                          # read user
PATCH  /api/v1/users/:id                          # update user
DELETE /api/v1/users/:id                          # delete user
```


## Teams

List is public.
Team create payloads accept `allow_create_infra` (defaults to `false`); list and detail responses include it.
Team PATCH accepts `allow_create_infra`, including `false`; omission preserves the current value.
New LDAP-synchronized teams also default to `false`. Only superusers can create, update, or delete teams.
Team membership writes use `{"users": [1, 2]}`.
Delete returns `409 Conflict` if the team deletion would delete a data source used by a block template.

```
GET    /api/v1/teams                              # list all teams
POST   /api/v1/teams                              # create team
GET    /api/v1/teams/:id                          # read team
PATCH  /api/v1/teams/:id                          # update team
GET    /api/v1/teams/:id/delete-preview           # preview deletion impact
DELETE /api/v1/teams/:id                          # delete team

GET /api/v1/teams/:id/members                     # list users in a team
POST /api/v1/teams/:id/members                    # add existing user(s) in a team
DELETE /api/v1/teams/:id/members                  # delete existing user(s) from a team
```


## Infras

Top-level, owned by a Team. List is public.
Create and update payloads use `team` for the owning team ID.
Creation by non-superusers requires the owning team to have `allow_create_infra=true`. Superusers bypass this setting.

```
GET    /api/v1/infras                             # list all infras
POST   /api/v1/infras                             # create infra
GET    /api/v1/infras/:id                         # read infra
PATCH  /api/v1/infras/:id                         # update infra
GET    /api/v1/infras/:id/delete-preview          # preview deletion impact
DELETE /api/v1/infras/:id                         # delete infra
```


## Data Sources

Dependent on Team.
Create responses include the owning team as `team`.
Delete returns `409 Conflict` if a block template uses the data source as its IaC or validator source.

```
GET    /api/v1/teams/:id/datasources              # list data sources for a team
POST   /api/v1/teams/:id/datasources              # create data source in a team
GET    /api/v1/datasources/:id                    # read data source
PATCH  /api/v1/datasources/:id                    # update data source
GET    /api/v1/datasources/:id/delete-preview     # preview deletion impact
DELETE /api/v1/datasources/:id                    # delete data source
POST   /api/v1/datasources/:id/sync              # trigger sync (git-type)
```


## Data Files

Dependent on Data Source.

```
GET    /api/v1/datasources/:id/files              # list files in a data source
POST   /api/v1/datasources/:id/files              # create file in a data source
GET    /api/v1/files/:id                          # read file
PATCH  /api/v1/files/:id                          # update file
DELETE /api/v1/files/:id                          # delete file
```


## Provider Types

Dependent on Infra.

Client can create a provider type with `name`, `link`, `version`, and optional
`secret_overrides`. Secret overrides are JSON Pointers to provider values and
may use `*` to traverse one collection level. `version` and `secret_overrides`
are patchable afterwards; an empty override list clears all overrides.
`schema` is read-only in the API. Lock state is exposed as `locked_by_job` (see
[ADR 0001](adr/0001-entity-job-locking.md)).
Schema refresh is triggered implicitly after create and after a real version
change. Override-only changes take effect immediately without refreshing the
stored provider schema. Provider type detail responses return the overrides and
an effective schema with resolved overrides marked as `x-secret`.
Create responses include the parent infra as `infra`.

```
GET    /api/v1/infras/:id/providertypes           # list provider types for an infra
POST   /api/v1/infras/:id/providertypes           # create provider type
GET    /api/v1/providertypes/:id                  # read provider type
PATCH  /api/v1/providertypes/:id                  # update provider type
GET    /api/v1/providertypes/:id/delete-preview   # preview deletion impact
DELETE /api/v1/providertypes/:id                  # delete provider type
POST   /api/v1/providertypes/:id/schemasync       # start schema syncing
```


## Providers

Dependent on Infra.
Create payloads use `provider_type` for the provider type ID. Create responses include the parent infra as `infra`.
Provider detail responses include read-only `defined_secrets`, a sorted list of JSON Pointers to non-null secret
values that are currently defined. Secret values remain omitted from `values`.

```
GET    /api/v1/infras/:id/providers               # list providers for an infra
POST   /api/v1/infras/:id/providers               # create provider
GET    /api/v1/providers/:id                      # read provider
PATCH  /api/v1/providers/:id                      # update provider
GET    /api/v1/providers/:id/delete-preview       # preview deletion impact
DELETE /api/v1/providers/:id                      # delete provider
```


## Block Templates

Dependent on Infra.
`form_fields` must be a JSON array. Use `[]` for templates with no form fields; `null` is invalid.
Only string fields support the optional `secret` flag.
Object fields declare scalar subfields in `schema`; arrays declare `item_type` and use `object_schema` for object
items. Nested schemas support only string, number, and boolean fields, without internal modes or secrets.
Required object and array values must be non-empty; optional containers may be empty.
Validator payloads use `validator: {"type":"javascript","data_source":1,"path":"validate.js","user_context":{}}`.
Omit `validator` or set it to `null` for templates without a validator.
`iac.path` is a local relative directory within its data source; use `.` for the data source root.

```
GET    /api/v1/infras/:id/blocktemplates          # list block templates for an infra
POST   /api/v1/infras/:id/blocktemplates          # create block template
GET    /api/v1/blocktemplates/:id                 # read block template
PATCH  /api/v1/blocktemplates/:id                 # update block template
GET    /api/v1/blocktemplates/:id/delete-preview  # preview deletion impact
DELETE /api/v1/blocktemplates/:id                 # delete block template
```


## Infra Scopes

Dependent on Infra. Granted to a Team. List is public.
Create payloads use `infra` for the infra ID and optional `granted_to` for the consumer team ID.
Read payloads expose `infra` and `granted_to` as relation links; `granted_to` is `null` when
the scope is not granted to a team. Scope payloads do not include `state`, `blocks`, or diff output.
Use `infra_id` to filter the top-level scope list by infra.

Create:

```json
{"infra": 1, "name": "prod", "deduplicator": "prd", "granted_to": 2, "default_provider": 3}
```

Update can patch `name`, `deduplicator`, `granted_to`, and `default_provider`. Omitting
nullable fields leaves them unchanged; setting them to `null` clears them.

Scope apply locks are persistent DB locks used while real infra changes are being applied.
An active lock blocks scope update/delete and block create/update/delete under that scope.
Reads and delete previews are not blocked. There is no background cleanup job; expired locks
are removed when a lock is acquired or checked. Blocked writes return `409 Conflict` with
category `entity_locked` and lock details in `extra`.

Calc diff and planned apply are background jobs. Calc diff accepts an optional
`{"block_ids":[10,20]}` body; omitted or `null` means all blocks and `[]` means no
blocks. Planned apply requires `{"plan_job_id":123}` for a completed diff job of the
same scope. Triggering these jobs requires infra ownership or the team granted access
to the scope. The response is the created job; poll `/api/v1/jobs/:id` for diff output.
Completed diff output includes `format`, `text`, and `has_diff`. The current `format` is
`tf-plan`, identifying the shared Terraform/OpenTofu human-readable plan dialect.

Resource import uses two independent background jobs. Calc import requires
`{"block_ids":[10,20]}` and accepts only blocks with status `new`. Its output is a sorted
`resources` array of `{"block":"app","resource":"module.app.aws_vpc.main"}` objects.
Do import requires `{"import_resources":[{"name":"module.app.aws_vpc.main","id":"vpc-123"}]}`.
Both jobs require infra ownership.
It runs one Terraform import command per item, continues after command failures, and stores
each command's `resource`, `status`, and `output` in the job output. All successes complete
the job, mixed results use `partially_completed`, and all failures use `failed`. Do import
persists successful state changes but does not update block statuses.

```
GET    /api/v1/scopes?infra=:id                 # list all visible scopes (consumer entry point)
POST   /api/v1/scopes                            # create a scope
GET    /api/v1/scopes/:id                        # read scope
PATCH  /api/v1/scopes/:id                        # update scope
GET    /api/v1/scopes/:id/delete-preview         # preview deletion impact
DELETE /api/v1/scopes/:id                        # delete scope
POST   /api/v1/scopes/:id/calcdiff               # schedule diff calculation
POST   /api/v1/scopes/:id/applyplanned           # schedule verified apply
POST   /api/v1/scopes/:id/calcimport             # discover import resource addresses
POST   /api/v1/scopes/:id/doimport               # import resource address/ID pairs
```


## Blocks

Dependent on Infra Scope.

```
GET    /api/v1/scopes/:id/blocks                 # list blocks in a scope
GET    /api/v1/blocktemplates/:id/blocks          # list blocks in a template

POST   /api/v1/scopes/:id/blocks                 # create block
GET    /api/v1/blocks/:id                         # read block
PATCH  /api/v1/blocks/:id                         # update block
GET    /api/v1/blocks/:id/delete-preview          # preview deletion impact
DELETE /api/v1/blocks/:id                         # delete block
```

Block list/detail responses include read-only `status`: `new`, `applied`, or `changed`.
Block lists accept `block_template=<id>`, repeated `block_template__in=<id>`,
`name__regex=<expression>`, `saved_filter=<id>`, `q`, `page`, `size`, and `sort`. Scope block
pickers combine the scope route with the template filter so a related-block
search cannot return blocks from another template.

Block `values` preserve the submitted state. Unset optional and internal fields are stored and returned as
`null`, even when their template field defines a default. Defaults are resolved only when generating IaC input.
Secret fields remain omitted from block detail responses.
Block detail responses include read-only `defined_secrets`, a sorted list of JSON Pointers to non-null secret values
that are currently defined.


## Saved Filters

Saved filters belong to an infra scope and store an opaque, non-empty object of block-list query parameters.
Lists are always ordered by `weight`, then `name`, and use the standard `page` and `size` parameters.
Owner-filter weights range from 0 to 999; consumer-filter weights range from 1000 to 1999.
Read payloads expose `type: "block"`; `bound_to` is the scope ID stored in `scope_id`.

Both infra owners and the team granted access to the scope can read all filters. Owner filters can only be managed by
the infra owner. Consumer filters can be managed by either side. Only infra owners can set `belongs_to_owner` to true.

```
GET    /api/v1/scopes/:id/savedfilters             # list saved filters in a scope
POST   /api/v1/savedfilters                        # create a saved filter
GET    /api/v1/savedfilters/:id                    # read a saved filter
PATCH  /api/v1/savedfilters/:id                    # update a saved filter
DELETE /api/v1/savedfilters/:id                    # delete a saved filter
```

## Jobs

Job ownership is captured as a set of teams when the job is scheduled. A current member of any owner
team, or a superuser, may read job detail, preview deletion, cancel, or delete the job. Cancellation is
available while the job is pending or running. Jobs can be deleted only after reaching a terminal status.
The job list remains available without ownership filtering. `started_by` is informational and remains in
responses even if the user is deleted; authorization does not depend on it. Terminal statuses are `completed`,
`partially_completed`, `failed`, and `cancelled`.

```
GET    /api/v1/jobs                               # list jobs
GET    /api/v1/jobs/:id                           # read job (status, output, logs)
POST   /api/v1/jobs/:id/cancel                    # cancel a pending or running job
GET    /api/v1/jobs/:id/delete-preview            # preview deletion impact
DELETE /api/v1/jobs/:id
```


## Actions

Non-CRUD operations that trigger background work.

```
POST   /api/v1/datasources/:id/sync               # pull latest files for a git data source
POST   /api/v1/scopes/:id/calcdiff               # calc the diff
POST   /api/v1/scopes/:id/applyplanned           # apply a verified diff job
POST   /api/v1/scopes/:id/calcimport             # discover import resource addresses
POST   /api/v1/scopes/:id/doimport               # import resources into state
```
