---
title: "Validation API client reference"
weight: 2
---

# Validation API client reference

Inside `validate(block, context)`, `context.client.get(path, query)` reads supported Infrabuf entities without an
HTTP round trip or an API token. It is a restricted service adapter, not a general HTTP client.

## Call and response

```javascript
var answer = context.client.get("/api/v1/infras/" + block.infra.iD + "/blocks", {
  scope: block.scope.iD,
  block_template: block.template.iD,
  values__environment: ["development", "staging"],
  page: 1,
  size: 50
});
if (!answer.ok) {
  return "Cannot read related blocks: " + answer.data.detail;
}
var items = answer.data.items;
```

The path must be a nonempty string beginning `/api/v1/`. Pass query parameters in the second argument as an object;
a query string appended to the path is ignored. The second argument may be omitted or null. Arrays represent repeated
query values. Invalid JavaScript argument types can throw, so use a plain object with supported parameter names.

| Response property | Meaning |
| --- | --- |
| `ok` | `true` on a successful read, otherwise `false`. |
| `status` | Status code, normally 200 for success. |
| `data` | Entity, list container, or error object. |

A list container has `items`, `total`, and `lastPage` (the internal JavaScript name). An error includes `code`,
`category`, and `detail`.
Check `ok` before reading entity/list properties. Returned Go structs use the current Goja property mapper, which
lowercases only the first letter.
Consequently an ID is `iD`, not `id`, and a list flag is `lastPage`, not REST JSON `last_page`.
Names and arrays are `name` and `items`. The data is already an object; do not call `JSON.parse` on it.

## Supported routes and boundaries

All paths below start with `/api/v1`:

| List route | Detail route | Boundary |
| --- | --- | --- |
| `/infras` | `/infras/{id}` | Infrastructure overview reads; not restricted to the current infrastructure. |
| `/scopes` | `/scopes/{id}` | Scope reads; not restricted to the current scope. |
| `/infras/{id}/providertypes` | `/providertypes/{id}` | Current infrastructure only. |
| `/infras/{id}/providers` | `/providers/{id}` | Current infrastructure only. |
| `/infras/{id}/blocktemplates` | `/blocktemplates/{id}` | Current infrastructure only. |
| `/infras/{id}/blocks` | `/blocks/{id}` | Current infrastructure only; any scope of it. |

Cross-boundary provider, provider-type, template, and block reads are denied. These reads are not authorized by
replaying the user's browser session; the adapter invokes services and applies the boundaries above. Providers and
blocks use their ordinary safe representations with marked secret values omitted.

There are no writes, arbitrary URLs, or routes for users, teams, jobs, data sources, or saved-filter records.
Narrow the infrastructure block list with `scope` and `block_template` criteria, for example
`scope: block.scope.iD` for blocks of the current scope.

## Query parameters

List routes use the same query parsing as their REST counterparts: `q`, `sort`, `page`, `size`, and entity-specific
filters. Pagination defaults to page 1 with 50 items; page and size must be positive. Read `total` and request more
pages when the result you need is not guaranteed to fit in one page.

Block lists support scope IDs, exact names, template IDs, statuses, validation flags, and top-level value filters; see
[custom and saved filters](../../using-infrastructure/filters/). Use `values__vlan: "100"` for a numeric value match,
or `values__enabled: "false"` for a boolean. This compares stored values, not Terraform outputs or form defaults.

For example, an owner can check that a named provider exists. Configure `infra_id` in the template's user context:

```javascript
var answer = context.client.get("/api/v1/infras/" + context.userContext.infra_id + "/providers", {
  name: "random-default",
  size: 1
});
if (!answer.ok) {
  return "Cannot read provider: " + answer.data.detail;
}
if (answer.data.items.length === 0) {
  return "The infrastructure owner must configure random-default";
}
```

The configured `infra_id` must be the current infrastructure. Place this fragment inside `validate`.
Use provider IDs in form values rather than assigning a provider's displayed name.

## Limits and failure handling

A block validation may make at most 20 client calls. Calls with invalid paths or failed reads also consume the budget;
a further call returns status 429. The JavaScript runtime also has its execution limit.

Unsupported routes return 404, malformed paths/queries can return 400, and disallowed reads return an authorization
error. Handle failure explicitly; accepting a block because an availability check failed undermines the check.

A client query observes saved records. It neither reserves a value nor makes concurrent validation requests mutually
exclusive. Avoid using a client uniqueness check as the sole guarantee of uniqueness in external infrastructure.
