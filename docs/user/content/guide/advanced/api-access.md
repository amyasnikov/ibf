---
title: "API access and tokens"
weight: 5
---

# API access and tokens

The REST API is rooted at `/api/v1`. Your instance serves its interactive API reference at `/api/v1/swagger/` and
its generated specification at `/api/v1/swagger/openapi.json`. Use that instance's specification for complete
request fields, routes, and response schemas.

## Authentication

The browser uses the HTTP-only `session_id` cookie created by login. Automation can use an API token:

```sh
curl --fail-with-body \
  -H "Authorization: Bearer $INFRABUF_TOKEN" \
  'https://infrabuf.example.com/api/v1/scopes?mine=true'
```

Set `INFRABUF_TOKEN` securely in your runtime; the command assumes it already contains a token. Use HTTPS.
When an Authorization header is present, the server uses it instead of falling back to a session cookie.
An invalid bearer token therefore fails even if the request also has a valid cookie.

Tokens inherit their owner's current permissions. A token does not independently grant access to a team or scope.
A token with `read_only: true` rejects protected POST, PATCH, PUT, and DELETE requests, including for a superuser.
This prevents scheduling diffs as well as applying changes, because scheduling is a POST operation.

## Create and revoke a token

Use the API Tokens screen to create a named token. Copy the secret at creation: subsequent reads return metadata,
not the secret. Set an expiration where appropriate; omitted/null `expires_at` means no expiration.
To rotate, create a replacement, update the integration, then delete the old token.

The creation API accepts:

```json
{"name": "scope-reader", "read_only": true, "expires_at": null}
```

POST this to `/api/v1/apitokens` using an authenticated session or a writable token. Ordinary users should omit
`user_id` to create a token for themselves. Superusers can supply `user_id` to create one for another user.
Owners can list/read/delete their tokens; superusers can manage all token metadata. Tokens have no update operation;
replace one when its properties need to change.

## Lists, updates, and errors

List endpoints accept pagination and documented filters. Defaults are page 1 and size 50. A list returns `items`,
`total`, and `last_page`; it does not echo page and size. Fetch additional pages when `last_page` is false.
The `mine=true` filter on infrastructures/scopes means the caller's actual team memberships, including for superusers.

PATCH requests normally update supplied fields. Some nullable settings can be explicitly cleared with null; consult
the endpoint schema. Block `values` is a replacement of ordinary values with special preservation of omitted secrets,
not a recursive merge. See [working with blocks](../../using-infrastructure/blocks/).

Errors include `code`, `category`, and `detail`, with field information where applicable. Treat 401 as an
authentication problem, 403 as denied access, and validation/conflict responses as requests to correct input or state.
Do not retry every error blindly.

## Asynchronous diff/apply

For a scope you can use:

```text
POST /api/v1/scopes/{id}/calcdiff
GET  /api/v1/jobs/{job_id}
POST /api/v1/scopes/{id}/applyplanned
```

The diff request can supply `{"block_ids": [11, 12]}` for explicit targets; omit it for the whole scope.
Poll the returned job ID until terminal, inspect its result, and retain human review before applying.
The apply request supplies `{"plan_job_id": 123}`, where 123 is the successful diff job for that scope.
The worker verifies the plan again before applying; changed plans require a new reviewed diff.

Job detail permissions use the teams recorded when scheduling. A read-only token can inspect an accessible job but
cannot schedule or cancel it. See [jobs](../../using-infrastructure/jobs/) for status meanings and recovery.

## Audit history

Creating, updating, and deleting infras, scopes, block templates, providers, provider types, blocks, data sources,
and data files leave audit entries. Accepted import and apply requests each leave one entry linked to their job,
whether the request targets selected blocks or the whole scope. Block entries and import and apply requests use the
scope as context and appear in the scope history. Infra, scope, block template, provider, and provider type entries
use the owning infra as context. Data source and data file entries use the owning team as context. Provider type
entries omit the synced schema.

Requesting a provider type schema sync or a data source sync leaves one entry linked to the sync job. Schema syncs
started automatically by creating a provider type or changing its version are covered by that create or update
entry. Files added, changed, or removed by a data source sync are not recorded individually.

Scope consumers and infra owners can list metadata with `GET /api/v1/scopes/{id}/auditentries`.
Team members can list all metadata recorded for their team with `GET /api/v1/teams/{id}/auditentries`.
Superusers can list all metadata with `GET /api/v1/auditentries`. Lists support pagination and documented filters;
the default order is newest first by creation time.

Use `GET /api/v1/auditentries/{id}` to inspect changed fields or workflow arguments.
`diff.changes` contains JSON Patch operations with both `old` and `value` keys.
Additions use `old: null`; removals use `value: null`; replacements contain the previous and new values.
Adding or deleting one entity produces one change at `/<entity_type>/<id>`.
Updates produce field-level changes below that path, such as `/block/123/values/region`.
Unchanged fields are omitted. Explicit `null` is retained.
Workflow entries omit `diff` and include scheduling inputs in `job.arguments`.
The workflow name is available in `job.workflow`.
Changed block and provider secrets and data source passwords appear only as paths in `diff.secret_changes`; their
values are never recorded. Data file entries record the path and checksum but never the contents; a contents change
is listed as `/data_file/<id>/data` in `diff.secret_changes`.
Deleting an entity also records related deletions from its delete preview in the same audit entry.
These changes use `/<entity_type>/<id>` paths, the deleted object's type, ID, and name in `old`,
and `value: null`.
Detail access requires current membership in any team recorded with the entry; superusers bypass this check.
History preserves object names even after rename or deletion.
Secret values are omitted; `secret_changes` identifies changed fields using paths such as `/block/123/values/token`.
