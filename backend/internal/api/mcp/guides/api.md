# MCP API usage

Create API tokens through the existing Infrabuf UI or REST API, not through MCP. Configure the client with
`Authorization: Bearer <token>`. MCP does not accept session cookies. Read-only tokens may search, read guides,
and execute GET operations, but cannot mutate objects or schedule jobs.

Typical discovery:
- `infrabuf_search` with `{"query":"scope diff"}`
- `infrabuf_describe` with `{"operation":"scopes.calcdiff"}`
- `infrabuf_execute` with `{"operation":"scopes.calcdiff","id":1,"body":{}}`

Execution uses one optional path `id`. Query values may be scalars or arrays for repeatable filters. Lists accept
`page`, `size`, `q`, and supported filters; keep pages small. PATCH bodies change only supplied fields. Explicit
JSON null matters for nullable fields. Secret values remain redacted in responses; omitting a secret on PATCH does
not reveal or replace it. Preview deletion before deleting resources with dependencies.

Operation failures are tool error results containing REST-compatible `code`, `category`, `detail`, and optional
`extra`. Transport authentication failures are HTTP 401 responses. Validation, authorization, conflicts, and
not-found errors do not indicate MCP transport failure.
