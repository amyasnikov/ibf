# MCP API usage

Create API tokens through the existing InfraBuffet UI or REST API, not through MCP. Configure the client with
`Authorization: Bearer <token>`. MCP does not accept session cookies. Read-only tokens may search, read guides,
and execute GET operations, but cannot mutate objects or schedule jobs.

Typical discovery:
- `ibf_search` with `{"query":"scope diff"}`
- `ibf_describe` with `{"operation":"scopes.calcdiff"}`
- `ibf_execute` with `{"operation":"scopes.calcdiff","id":1,"body":{}}`

Search accepts concrete paths such as `/api/teams/42/members` and templates such as `/api/teams/{id}/members`.
Add an HTTP method to narrow matches on a shared route, for example `GET /api/teams/42/members`.

Execution uses one optional path `id`. Query values may be scalars or arrays for repeatable filters. Lists accept
`page`, `size`, `q`, and supported filters. Keep pages small. `teams.list_members` returns a JSON object with an
`items` array. Use `ibf_describe` to find the accepted body keys. REST and MCP ignore unsupported keys in
`POST` and `PATCH` bodies and process the supported fields normally. PATCH changes only supplied fields. Use
explicit JSON null for supported nullable fields when clearing them. Secret values remain redacted in responses.
Omitting a secret on PATCH retains it. Preview deletion before deleting resources with dependencies.

Successful changes that InfraBuffet records in its audit log return a second text block with a link to the changelog of
the token owner, filtered to entries created since that call. When reporting the result of a task that changed data,
give the user the link from the task's first change; it covers every later change too. Mention that opening it
requires signing in to InfraBuffet as the token owner or as a superuser.

Operation failures are tool error results containing REST-compatible `code`, `category`, `detail`, and optional
`extra`. Transport authentication failures are HTTP 401 responses. Validation, authorization, conflicts, and
not-found errors do not indicate MCP transport failure.
