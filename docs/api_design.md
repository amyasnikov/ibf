# API Design

## LDAP settings

`GET /api/settings` and `PATCH /api/settings` are restricted to superusers. Updates recursively merge supplied
fields with stored settings. Omitted fields, including the bind password, retain their stored values.
Explicit false and empty-string values are applied, and the merged settings are validated before saving.
The LDAP bind password is accepted on update but is never returned by the API.

LDAP team sync silently skips new groups whose generated short name is already taken, including collisions within
the same sync. Login continues without membership in the skipped group. Existing teams are matched by external identity.

Base path: `/api`

The API has one unversioned contract. Breaking changes require clients to update with the application.

OpenAPI spec: `/api/swagger/openapi.json`
Swagger UI: `/api/swagger/index.html`

## MCP adapter

The server exposes a Streamable HTTP Model Context Protocol endpoint at `/mcp` using the official Go MCP SDK. It
accepts only `Authorization: Bearer <API token>` when authentication is enabled; session cookies are not accepted.
The existing `DisableAuth` mock caller remains available for local development. Authentication failures are HTTP
401 responses. Operation validation, authorization, conflicts, and domain failures are MCP tool error results with
the REST error fields `code`, `category`, `detail`, and `extra`.

Exactly four tools are exposed: `ibf_search` discovers operations, `ibf_describe` returns resolved
OpenAPI path/query/body schemas and workflow notes, `ibf_execute` invokes an operation directly through its
service, and `ibf_docs` lists or reads agent guides. The guides are also resources under `ibf://docs/`.
Execution input is `{operation, id?, query?, body?}`. Stable operation IDs such as `scopes.list` and
`scopes.applyplanned` map one-to-one to protected REST methods and paths; MCP does not expose a tool per route.
MCP preserves service response fields and secret redaction. Its `teams.list_members` result wraps the member array
in `{ "items": [...] }`.

A successful `ibf_execute` call of an operation that records audit entries is wrapped with `audited(...)` in the
catalog. Its result keeps the REST-shaped structured content and the matching JSON text block, followed by a second
text block that names the API token owner and links to
`<base>/admin/users/<owner ID>/changelog?created_after=<call start, RFC 3339>`. The link names the owner rather than
using `/profile/changelog`, because the browser may be signed in as a different user. The base is
`IBF_PUBLIC_URL` when set; otherwise it is derived per request from `X-Forwarded-Proto`/`X-Forwarded-Host`, falling
back to the request scheme and `Host`. Read operations, failures, and unaudited mutations carry no link.

API-token CRUD is deliberately excluded: `/api/apitokens` remains available only through REST and the UI. Public
login/logout, health, and Swagger routes are also outside the operation catalog. Every new protected REST operation
must either join the MCP catalog or be explicitly excluded with its reason. The catalog fails to build when an
operation is missing from OpenAPI, and a unit test checks that the catalog covers every protected REST route and
declares the same API-token grant as the route's REST group.

## Conventions

- All entity paths use plural, lowercase, concatenated names
- One path contains at most one ID
- Top-level entities: `GET /api/<entities>` for listing
- Dependent entities: `GET /api/<parent>/:id/<children>` for listing within parent context
- Individual entity: `GET`, `PATCH`, `DELETE` on `/api/<entities>/:id`
- Create: `POST` to the same path as the list endpoint
- Delete preview: `GET /api/<entities>/:id/delete-preview`, except users, files, and saved filters.
  These types have no deletion impacts; existence, permissions, and validation are checked on `DELETE`.
- Custom actions: `POST /api/<entities>/:id/<action>`
- Relation fields use the relation name without an `_id` suffix. Write payloads pass IDs directly
  (for example, `"team": 10`), while read payloads and create responses expose relation links
  (for example, `"team": {"id": 10, "name": "TST"}`).
- `POST` and `PATCH` ignore unsupported request-body keys and process supported keys normally. Use the operation's
  request schema to find supported keys. Structured values such as block values follow their own schema rules.
- List responses are summaries. Use the entity detail route for job output and logs, data source
  type values, provider values, provider-type schemas, block values, template form fields and
  validator context, scope state, and infra descriptions. Job arguments, infra executable and
  configuration fields, and user team memberships remain available in list responses.
- Request binding, domain validation, and duplicate-value errors use the `validation` category and
  return JSON request paths in `extra.field_errors[].field_name`.
- Error `detail` is a one-line summary, for example `Block validation failed.`; it does not repeat the specifics in
  `extra`, such as field errors, schema errors, or lock details.
- JSON Schema violations use JSON paths in `extra.field_errors[].schema_errors`. Each missing required property is
  reported separately at its property path with the message `field is required`.


## Audit history

Audit history records explicit create/update/delete of infras, infra scopes, block templates, providers, provider
types, blocks, data sources, and data files, and accepted manual planned-apply, import, provider type schema sync,
provider sync, and data source sync requests. A provider sync configuration PATCH records changes to the infra and
provider types whose configuration changed. Workflow entries link to their job. Infra, block template,
provider, and provider type entries use the owning infra as context; scope entries use the scope itself; data source
and data file entries use the data source. A delete entry also lists the entities removed with it. Other entity
changes, calculations, schema syncs scheduled by provider type create or version change, files written by a data
source sync, and cancellations are not audited. Provider type entries never include the synced schema. Data file entries record `path` and
`checksum`, never contents.

```
GET /api/scopes/:id/auditentries   # scope consumer or infra owner; superusers bypass
GET /api/teams/:id/auditentries    # team member; superusers bypass; optional context_infra or context_datasource
GET /api/users/:id/auditentries    # the user themself; superusers bypass; entries filtered to the path actor
GET /api/auditentries              # superusers only
GET /api/auditentries/:id          # recorded reader team member; superusers bypass; includes diff or job arguments
```

Entries have `id`, `created_at`, `actor`, `object`, `context`, `action`, and a nullable `job` (`id`, `workflow`).
Links are `{entity_type, id, name}` with current names; the name captured at action time is shown only after the
entity is deleted. Block entries use the block as object and its scope as context; scope entries use the scope as
both object and context. Both have no `job`. Workflow entries have action `execute` and no `diff`.
`apply_planned` and `do_import` entries use the scope as object and context; `job.arguments` holds plan job and
block IDs or import resource names and IDs. `provider_type_schema_sync` entries use the provider type as object and
its infra as context, with `job.arguments` `{"provider_type_id": ...}`. `datasource_sync` entries use the data source
as object and context, with `job.arguments` `{"data_source_id": ...}`. Provider sync uses the infra as object and
context. Its job arguments identify the infra and any selected provider types.

Each entry links its context and the context's ancestors: a scope context links the scope, its infra, and the
infra's team; an infra context links the infra and its team; a data source context links the data source and its team;
a team context links the team. Deleting a linked entity clears its link and keeps the entry. `context` is the most
specific remaining link, so a block entry shows its infra after its scope is deleted, and a data file entry shows its
team after its data source is deleted. With no links left, `context` has an empty `entity_type`, `id` 0, and the
name captured at action time.

Lists return `{total, last_page, items}` with metadata only by default. All four list routes accept `detail=true` to
return full entries with `details_status` set to `available` or `forbidden`. Available entries include the same
sanitized `diff` or `job.arguments` as the individual endpoint, including valid empty values. Forbidden entries retain
their metadata but omit the diff and job arguments. Without `detail=true`, lists omit `details_status`, `diff`, and
`job.arguments`. Detail access requires membership in any team recorded for the entry, or superuser access. A detailed
page loads its details in the list query and uses one caller-membership query for a non-superuser, rather than one query
per entry; denied entries do not change totals or pagination.

Lists accept `id`, `page`, `size`, `q`, `sort`, `object_type`, `object`, `actor`, `action`, `workflow`, `job`,
`created_after`, and `created_before`. `id`, `object_type`, `object`, `actor`, `action`, `workflow`, and `job` are
repeatable and combine values with OR (`?id=10&id=20&id=30`, `?job=10&job=11`). `object` takes `<entity_type>:<id>`,
so `?object=data_source:10&object=infra:20` matches data source 10 and infra 20 only; an invalid value returns a
`validation` error. `object_type` matches entries of the given entity types. The global and user lists
also accept `context_scope`, `context_infra`, `context_team`, and `context_datasource`, which match entries linked to
that scope, infra, team, or data source: an infra filter returns entries of the infra and of its scopes, blocks,
templates, providers, and provider types; a data source filter returns entries of the data source, its manual data file
changes, and its sync requests; a team filter returns entries of all its infras, data sources, and data files. The team
route also accepts `context_scope`, `context_infra`, and `context_datasource`. The user route ignores `actor` because
its path already fixes the actor; it returns an empty page to a superuser for an unknown user and retains history for
deleted users. These filters miss entries of deleted entities; find those by `object`, `actor`, or `q`. `q` searches
object, actor, and job names, plus context names on the global and user lists, and never searches diff content. `sort`
takes `id` or `created_at`, with `-` for descending; the default is `created_at DESC`. `created_after` and
`created_before` take RFC 3339 timestamps and match entries created at or after and at or before the given instant, so
they bound an inclusive time range. Invalid timestamps return a `malformed` error. The scope route returns entries
linked to the scope, so block entries and execution entries appear together, ignores context parameters, and keeps
entries for deleted blocks, along with the scope's own create and update entries. Scope access uses the block-list
permissions; regular users get 404 for a missing scope. Entries of a deleted scope lose their scope link, so the scope
route no longer returns them.

Entry details of create/update/delete add `diff` with `changes` and `secret_changes`, both always arrays.
`secret_changes` lists changed fields whose values are never recorded: block and provider secrets, the data source
`/data_source/:id/type_values/password`, and `/data_file/:id/data` when data file contents change (always on data
file create and delete):

```json
{
  "changes": [{"op": "replace", "path": "/block/123/values/region", "old": "eu", "value": "us"}],
  "secret_changes": ["/block/123/values/token"]
}
```

`changes` holds JSON Patch `add`, `remove`, and `replace` operations in application order, each with `old` and `value`
(`old` is `null` for add, `value` is `null` for remove). Any JSON is accepted, and an explicit `null` differs from an
absent property. Paths use JSON Pointer escaping; `/-` appends to arrays.

- Create: one `add` at `/<entity_type>/<id>` with the sanitized object as `value`.
- Delete: one `remove` at that path with the sanitized object as `old`, plus one per transitive cascade object in the
  delete preview (`old` is `{entity_type, id, name}`; blockers are excluded). Related deletions share the entry.
- Update: field-level changes below the object path, such as `/block/123/name`.

Patches compare name, scope/template links, and sanitized values; block status and outputs are excluded. Scope patches compare
name, infra and default-provider links, deduplicator, and grant; the machine-managed state is excluded.
Template-marked secrets are removed before comparison. `secret_changes` lists entity-prefixed paths without values
or hashes, and omitted secrets produce no marker.

Writes and scheduling commit atomically with their entries, which survive deletion of referenced objects, scopes,
users, and jobs. Reader teams are not exposed; detail access requires current membership in any of them, and
superusers bypass. Block entries are readable by the scope owner and consumer teams; scope entries are readable by
the infra owner team only.

## Auth

```
POST   /api/login                              # login
POST   /api/logout                             # logout
```


## API tokens

Protected endpoints accept either a session cookie or `Authorization: Bearer <token>`.
An explicitly supplied invalid authorization header returns `401`, even with a valid session cookie.
Tokens inherit the owner's current permissions. Browser authentication continues to use sessions.

Creating tokens requires session authentication and creates a token for the current user; bearer requests receive
`403`. Supply `name`, an optional `grants` object with `write`, `workflows`, and `apply` flags (each defaults to
`false`), and optional `expires_at`; omitted or null expiry means the token never expires. The credential has the format
`ibf_<positive integer ID>.<base64url secret>` and is returned only once, in the create response's `token` field.
Only the secret hash is stored.

Metadata includes `id`, `name`, `user: {id, name}`, `grants: {write, workflows, apply}`, `expires_at`,
and `created_at`. Every token can read whatever the owner can read. Grants limit protected `POST`, `PATCH`, `PUT`,
and `DELETE` requests, even for superusers; a missing grant returns `403`:

- `grants.apply`: `POST /api/scopes/:id/applyplanned`.
- `grants.workflows`: `POST /api/datasources/:id/sync`, `/api/providertypes/:id/schemasync`,
  `/api/infras/:id/providersync`,
  `/api/scopes/:id/calcdiff`, `/api/scopes/:id/calcimport`, `/api/scopes/:id/doimport`, and `/api/jobs/:id/cancel`.
- `grants.write`: every other mutating request, including `DELETE /api/jobs/:id` and token revocation. Workflows
  scheduled as a side effect of a write, such as the schema sync after a provider type create, need only this grant.

A token with all three grants has the owner's normal permissions, except that tokens can never create tokens or
change passwords (see Users). Session authentication is unaffected by grants.
Ordinary users can list, read, and delete their own tokens; superusers can list, read, and delete all tokens.
Listing uses the standard `{total, last_page, items}` response and accepts
`page`, `size`, `q`, `name`, `user`, `mine`, `allow_write`, `allow_workflows`, `allow_apply`, and `sort`.
Each grant filter selects tokens with (`true`) or without (`false`) that grant. Omission selects both.
The `user` parameter filters by owner ID within the caller's visible tokens.
`mine=true` limits results to the caller's own tokens, including for superusers.
`mine=false` or omitting `mine` adds no filter. `mine` and `user` filters combine when both are supplied.
Sortable fields are `id`, `name`, `created_at`, and `expires_at`, with `-` for descending order.
Tokens are ordered by creation time descending by default. Deletion immediately revokes authentication;
deleting the owner also deletes their tokens.

```
POST   /api/apitokens                          # create token (201)
GET    /api/apitokens                          # list visible token metadata
GET    /api/apitokens/:id                      # read token metadata
DELETE /api/apitokens/:id                      # revoke token (204)
```

## Users

Superuser-only for create/update/delete. List is public. Team membership is managed through this API.
Bearer requests can't change passwords, and creating users requires a token with all three grants; both return
`403` otherwise.

```
GET    /api/users                              # list all users
POST   /api/users                              # create user
GET    /api/users/me                           # read current user
GET    /api/users/:id                          # read user
PATCH  /api/users/:id                          # update user
DELETE /api/users/:id                          # delete user
```


## Teams

List is public.
Team create payloads accept `allow_create_infra` (defaults to `false`); list and detail responses include it.
Team PATCH accepts `allow_create_infra`, including `false`; omission preserves the current value.
New LDAP-synchronized teams also default to `false`. Only superusers can create, update, or delete teams.
Team membership writes use `{"users": [1, 2]}`.
Delete returns `409 Conflict` if the team deletion would delete a data source used by a block template.

```
GET    /api/teams                              # list all teams
POST   /api/teams                              # create team
GET    /api/teams/:id                          # read team
PATCH  /api/teams/:id                          # update team
GET    /api/teams/:id/delete-preview           # preview deletion impact
DELETE /api/teams/:id                          # delete team

GET /api/teams/:id/members                     # list users in a team
POST /api/teams/:id/members                    # add existing user(s) in a team
DELETE /api/teams/:id/members                  # delete existing user(s) from a team
```


## Infras

Top-level, owned by a Team. List is public.
Create and update payloads use `team` for the owning team ID.
Creation by non-superusers requires the owning team to have `allow_create_infra=true`. Superusers bypass this setting.
The `type` field accepts `terraform` or `opentofu` and cannot be changed after creation. PATCH may omit it or
submit the existing value; attempting to change it returns a field-level `validation` error and persists none of the
requested changes. The `executable` remains editable and must be a normalized absolute POSIX path, such as
`/usr/bin/terraform` or `/usr/bin/tofu`. Every worker must provide a Terraform-compatible CLI at that path with
JSON version output (`version -json`). All OpenTofu releases support this interface.

```
GET    /api/infras                             # list all infras
POST   /api/infras                             # create infra
GET    /api/infras/:id                         # read infra
PATCH  /api/infras/:id                         # update infra
GET    /api/infras/:id/delete-preview          # preview deletion impact
DELETE /api/infras/:id                         # delete infra
```


## Data Sources

Dependent on Team.
Create takes the owning team ID as `team` in the request body and returns it as a link `team` in the response.
Delete returns `409 Conflict` if a block template uses the data source as its IaC or validator source.
List returns data sources readable by the caller and uses the standard `{total, last_page, items}` response.
It accepts `page`, `size`, `q`, `sort`, `name`, `type`, `team` (owner team ID filter), and `mine`.
`mine=true` restricts results to data sources owned by the caller's teams, including for superusers.
`mine=false` or omitting `mine` adds no ownership filter. `team` and `mine` combine as filters on the readable set.

```
GET    /api/datasources                        # list data sources readable by the caller
POST   /api/datasources                        # create data source (owner team ID in `team`)
GET    /api/datasources/:id                    # read data source
PATCH  /api/datasources/:id                    # update data source
GET    /api/datasources/:id/delete-preview     # preview deletion impact
DELETE /api/datasources/:id                    # delete data source
POST   /api/datasources/:id/sync              # trigger sync (git-type)
```


## Data Files

Dependent on Data Source.

```
GET    /api/datasources/:id/files              # list files in a data source
POST   /api/datasources/:id/files              # create file in a data source
GET    /api/files/:id                          # read file
PATCH  /api/files/:id                          # update file
DELETE /api/files/:id                          # delete file
```


## Provider Types

Dependent on Infra.

Client can create a provider type with `name`, `link`, `version`, and optional
`secret_overrides`. Secret overrides are JSON Pointers to provider values and
may use `*` to traverse one collection level. `version`, `secret_overrides`, and
`default_values` are patchable afterwards; create requests do not accept defaults. An empty override list clears all
overrides. Set `name` and `link` at creation. A PATCH with no effective changes returns a validation error.
`default_values` must be a JSON object and requires a usable synced provider schema. Supplied fields must conform to
that schema. Top-level required fields are checked when creating or updating each provider's effective configuration.
Omitted secrets are preserved, supplied secrets are replaced, and explicit `null` clears a default secret.
Removing a default for a required field is rejected while any provider lacks a local value for that field or an
enabled sync rule lacks its binding.
`schema` is read-only in the API. Lock state is exposed as `locked_by_job` (see
[ADR 0001](adr/0001-entity-job-locking.md)).
Schema refresh is triggered implicitly after create and after a real version
change. Override-only and default-only changes take effect immediately without refreshing the stored provider schema.
Provider type list and detail responses include `provider_count`, the number of providers using the type.
Provider type detail responses return the overrides and an effective schema with resolved overrides marked as
`x-secret`. They also return recursively secret-redacted `default_values` and `default_value_meta`. The metadata
contains only defined secrets, keyed by JSON Pointer, with `secret: true`; undefined secrets are omitted.
Manual schema sync is for an explicit refresh or retry. While a job holds the lock, the request returns
`409 entity_locked` with the active job ID in `extra.job_id`.
Create responses include the parent infra as `infra`.
A provider type cannot be deleted while providers use it or while a block uses a block template that relies on it:
its delete preview lists them under `preventing_deletion` and `DELETE` returns `409` (`deletion_blocked`). Block
templates relying on the type are cascade-deleted unless a block uses them.

```
GET    /api/infras/:id/providertypes           # list provider types for an infra
POST   /api/infras/:id/providertypes           # create provider type
GET    /api/providertypes/:id                  # read provider type
PATCH  /api/providertypes/:id                  # update provider type
GET    /api/providertypes/:id/delete-preview   # preview deletion impact
DELETE /api/providertypes/:id                  # delete provider type
POST   /api/providertypes/:id/schemasync       # start schema syncing
```


## Providers

Dependent on Infra.
Create payloads use `provider_type` for the provider type ID. Create responses include the parent infra as `infra`.
Create and update `values` must be JSON objects containing explicit local overrides. Effective configuration is a
shallow merge of provider-type defaults followed by provider values: every supplied local value wins, including
`null`, false, zero, empty strings, and empty containers. Local objects replace default objects rather than merging
recursively. Defaults can satisfy required schema fields.
Provider detail responses return recursively secret-redacted `effective_values` and read-only `value_meta`, not local
`values` or `defined_secrets`. Metadata is exception-only: inherited non-secret values have
`{"source":"provider_type"}`, local defined secrets have `{"secret":true}`, and inherited defined secrets have both
fields. A wholly secret inherited value needs only its secret entry. Ordinary local values and undefined secrets have
no metadata entry. Nested paths use JSON Pointer escaping and array indices; ordinary children of an inherited
top-level object inherit its origin without duplicate entries.
Update patches `values` and `managed_by_sync`. Omitted local secrets are preserved, supplied secrets are replaced, and
explicit `null` clears the local secret. Clearing an override can therefore expose a provider-type default again.
`values` cannot change while the provider is managed by sync, unless the same request sets `managed_by_sync` to false.
A provider cannot be deleted while it is recorded in the IaC state of a scope (a resource of that scope still uses
it): its delete preview lists such scopes under `preventing_deletion` and `DELETE` returns `409`
(`deletion_blocked`). Destroy the resources by applying the scope without the blocks using the provider first.
A provider also cannot be deleted while a block uses it; its delete preview lists those blocks under
`preventing_deletion`.

```
GET    /api/infras/:id/providers               # list providers for an infra
POST   /api/infras/:id/providers               # create provider
GET    /api/providers/:id                      # read provider
PATCH  /api/providers/:id                      # update provider
GET    /api/providers/:id/delete-preview       # preview deletion impact
DELETE /api/providers/:id                      # delete provider
```

### Provider sync

Infra owners use one endpoint to read the shared source and rules, change them, or enqueue a job.

```text
GET    /api/infras/:id/providersync
PATCH  /api/infras/:id/providersync
POST   /api/infras/:id/providersync
```

GET returns `data_source`, `rules`, and `locked_by_job`. Rule entries include a `provider_type` link.
PATCH accepts `data_source` and `rules`; an omitted key keeps its value. `data_source` takes an ID or `null`, and the
source must belong to the infra's owner team. Rules require a source. A supplied `rules` array replaces all rules:
a provider type missing from it loses its rule, and its providers stop being managed by sync. Each rule supplies
`provider_type`, `enabled`, `file`, `name_path`, and `fields`. PATCH returns `409` while a provider sync job runs.

```json
{
  "data_source": 42,
  "rules": [{
    "provider_type": 17,
    "enabled": true,
    "file": "devices.json",
    "name_path": "/name",
    "fields": [{"field_name": "host", "path": "/address"}]
  }]
}
```

The file contains a JSON array of records. A rule reads names and field values through JSON Pointers. A missing field
value is omitted from the provider's local values; schema validation then accepts it if the property is optional or
has a default, and rejects it if the property is required without a default. An explicit `null` remains a value.
Saving a new or changed enabled rule requires a stored schema, and each required property needs a binding or a
provider-type default. A disabled rule is a draft: it is checked only for its file, pointers, and unique field names,
so a rule can always be disabled. Sync validates enabled rules again when it runs.

POST accepts an optional `provider_type_ids` list. Omitting it selects all enabled rules. Use the job
response to follow the sync. Results in `output.provider_types` include counts, conflicts, retained
providers and their blockers, and per-type errors. A failed file leaves its type untouched.
Each successful type reconciles by provider name. It skips collisions with manual providers and other
types. It deletes missing managed providers only when they have no block, scope default, or saved
state reference. An empty array is a valid inventory.

Provider sync and scope jobs (diff, apply, and import) of one infra never run at the same time. POST returns `409`
while a scope job holds a lock, and scope jobs return `409` while a provider sync runs.

Provider responses expose `managed_by_sync`. Owners can set it in either direction through provider PATCH.
Setting it to true requires a rule for that type. Sync owns a managed provider's local values and replaces them
from the file. Saving rule configuration and running sync are separate requests.


## Block Templates

Dependent on Infra.
`form_fields` must be a JSON array. Use `[]` for templates with no form fields; `null` is invalid.
Only string fields support the optional `secret` flag.
Number fields accept only integers unless the optional `float` flag is `true`; without it, `default`, `min`, and `max`
must be integers too.
Object fields declare scalar subfields in `schema`; arrays declare the item field in `item_schema` (an object with
`type` of string, number, boolean, or object). The item takes the array's name, is always required, and sets no
`name`, `mode`, or `default`; it may carry the type's constraints (`choices`, `regex`, `min`, `max`, `float`) and,
for objects, a nested `schema` list. Nested schemas support only string, number, and boolean fields, without internal
modes or secrets.
A `context` field is top-level only, must use `internal` mode when set, and cannot have `verbose_name` or
`description`. A template may declare at most one. InfraBuffet passes it to the module under its name as
`{"block_name": ..., "deduplicator": ...}`; block `values` never contain it, and a submitted value is ignored.
Required object and array values must be non-empty; optional containers may be empty.
Validator payloads use `validator: {"type":"javascript","data_source":1,"path":"validate.js","user_context":{}}`.
Omit `validator` or set it to `null` for templates without a validator.
Optional `validator.user_context` accepts a JSON object or `null`. Other JSON values return a field-level `422`.
`iac.path` is a local relative directory within its data source; use `.` for the data source root.
A block template cannot be deleted while a block uses it or while a block uses a template that depends on it. Its
delete preview lists those blocks under `preventing_deletion` and `DELETE` returns `409` (`deletion_blocked`).
Dependent block templates without blocks are cascade-deleted.

```
GET    /api/infras/:id/blocktemplates          # list block templates for an infra
POST   /api/infras/:id/blocktemplates          # create block template
GET    /api/blocktemplates/:id                 # read block template
PATCH  /api/blocktemplates/:id                 # update block template
GET    /api/blocktemplates/:id/delete-preview  # preview deletion impact
DELETE /api/blocktemplates/:id                 # delete block template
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
to the scope. The response is the created job; poll `/api/jobs/:id` for diff output.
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
GET    /api/scopes?infra=:id                 # list all visible scopes (consumer entry point)
POST   /api/scopes                            # create a scope
GET    /api/scopes/:id                        # read scope
PATCH  /api/scopes/:id                        # update scope
GET    /api/scopes/:id/delete-preview         # preview deletion impact
DELETE /api/scopes/:id                        # delete scope
POST   /api/scopes/:id/calcdiff               # schedule diff calculation
POST   /api/scopes/:id/applyplanned           # schedule verified apply
POST   /api/scopes/:id/calcimport             # discover import resource addresses
POST   /api/scopes/:id/doimport               # import resource address/ID pairs
```


## Blocks

Dependent on Infra Scope. Every block also belongs to the scope's infra; the block's scope and template always share it.

```
GET    /api/infras/:id/blocks                  # list blocks in an infra (narrow with scope/template filters)

POST   /api/blocks                             # create block; the scope is in the body
GET    /api/blocks/:id                         # read block
PATCH  /api/blocks/:id                         # update block
GET    /api/blocks/:id/delete-preview          # preview deletion impact
DELETE /api/blocks/:id                         # delete block
```

Block list/detail responses include `scope` and `infra` links and read-only `status`: `new`, `applied`, or `changed`.
The create body requires `scope`, `name`, `block_template`, and `values`; `owner_managed` is optional.
Blocks also expose `owner_managed`, defaulting to `false` on creation. Only infra owners and superusers can
create blocks with `owner_managed=true`, or edit/delete those blocks. Consumers retain read access.
The flag is immutable and omitted from the update DTO; submitting it in a PATCH has no effect.
Owner-managed blocks may reference only other owner-managed blocks in the same scope. This is validated
on creation and update, including references introduced by template validators.
Block lists accept `scope=<id>`, repeated `scope__in=<id>`, `block_template=<id>`, repeated
`block_template__in=<id>`, `name__regex=<expression>`, `owner_managed=true|false`, `saved_filter=<id>`, `q`, `page`,
`size`, and `sort`. Without a scope filter the list covers every scope of the infra.
A saved filter applies only when it is bound to a scope of the requested infra; it then also limits the list to that
scope. Other saved filters are ignored.
Scope block pickers combine the `scope` and `block_template` filters so a related-block search cannot return blocks
from another scope or template.
Omitting `owner_managed` includes both kinds of blocks. Saved block filters support the same flag.

Block `values` preserve the submitted state. Unset optional and internal fields are stored and returned as
`null`, even when their template field defines a default. Defaults are resolved only when generating IaC input.
Secret fields remain omitted from block detail responses. Context fields are never stored in `values`.
Block detail responses include read-only `defined_secrets`, a sorted list of JSON Pointers to non-null secret values
that are currently defined.
Block detail responses also include read-only `outputs`: the block module's output values from the last successful
planned apply that covered the block. They start as `{}` and are replaced as a whole on each such apply. Module
outputs marked `sensitive` are never stored or returned. Diff calculation does not change `outputs`, and update
requests ignore the field.


## Saved Filters

Saved filters belong to an infra scope and store an opaque, non-empty object of block-list query parameters.
Lists are always ordered by `weight`, then `name`, and use the standard `page` and `size` parameters.
Owner-filter weights range from 0 to 999; consumer-filter weights range from 1000 to 1999.
Read payloads expose `type: "block"`; `bound_to` is the scope ID stored in `scope_id`.

Both infra owners and the team granted access to the scope can read all filters. Owner filters can only be managed by
the infra owner. Consumer filters can be managed by either side. Only infra owners can set `belongs_to_owner` to true.

```
GET    /api/scopes/:id/savedfilters             # list saved filters in a scope
POST   /api/savedfilters                        # create a saved filter
GET    /api/savedfilters/:id                    # read a saved filter
PATCH  /api/savedfilters/:id                    # update a saved filter
DELETE /api/savedfilters/:id                    # delete a saved filter
```

## Jobs

Job ownership is captured as a set of teams when the job is scheduled. A current member of any owner
team, or a superuser, may read job detail, preview deletion, cancel, or delete the job. Cancellation is
available while the job is pending or running. Jobs can be deleted only after reaching a terminal status.
The job list remains available without ownership filtering. `started_by` is informational and remains in
responses even if the user is deleted; authorization does not depend on it. Terminal statuses are `completed`,
`partially_completed`, `failed`, and `cancelled`.

```
GET    /api/jobs                               # list jobs
GET    /api/jobs/:id                           # read job (status, output, logs)
POST   /api/jobs/:id/cancel                    # cancel a pending or running job
GET    /api/jobs/:id/delete-preview            # preview deletion impact
DELETE /api/jobs/:id
```


## Actions

Non-CRUD operations that trigger background work.

```
POST   /api/datasources/:id/sync               # pull latest files for a git data source
POST   /api/scopes/:id/calcdiff               # calc the diff
POST   /api/scopes/:id/applyplanned           # apply a verified diff job
POST   /api/scopes/:id/calcimport             # discover import resource addresses
POST   /api/scopes/:id/doimport               # import resources into state
```
