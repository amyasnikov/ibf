# Read records inside a block validator

Use `context.client.get(path, query)` from `validate(block, context)`. The client reads saved InfraBuffet records
through supported GET routes. Use a path starting with `/api/` and provide query filters in the second argument.
An array in that argument becomes repeated query values.

The result has `ok`, `status`, and `data`. Check `ok` before using the data. A list has `data.items`, `data.total`,
and `data.last_page`. An error has `data.code`, `data.category`, and `data.detail`.

## Check a selected block's protocol

For a required `block` field named `pool`, the value holds the selected block ID. Read the selected block's
stored `protocol` value when checking a listener.

```javascript
function validate(block, context) {
  var poolId = block.values.pool;
  var pool = context.client.get("/api/blocks/" + poolId);
  if (!pool.ok) return "Cannot read the selected pool: " + pool.data.detail;
  var protocol = pool.data.values && pool.data.values.protocol;
  if (!protocol) return "Set a protocol on the selected pool";
  if (protocol !== block.values.protocol) return "Listener and pool protocols must match";
  return null;
}
```

Use a block's detail route for `values`. List routes return summaries. The client can read only saved records,
so a successful lookup does not reserve anything against concurrent changes.

## Supported paths

All paths in this table are relative to `/api`.

| List and detail paths | Reach |
| --- | --- |
| `/infras`, `/infras/{id}` | Infrastructures. |
| `/scopes`, `/scopes/{id}` | Scopes, including detail state. |
| `/infras/{id}/providertypes`, `/providertypes/{id}` | Current infrastructure. |
| `/infras/{id}/providers`, `/providers/{id}` | Current infrastructure. Secret fields are omitted. |
| `/infras/{id}/blocktemplates`, `/blocktemplates/{id}` | Current infrastructure. |
| `/infras/{id}/blocks`, `/blocks/{id}` | Any scope in the current infrastructure. Secret values are omitted. |

The client uses its own read permissions, including access to scope details and Terraform state across infrastructures.
Treat validator code as trusted with that access. Calls require no API token. Each run allows up to 20 reads, including
failed calls. Further calls return 429.

For block lists, use filters such as `scope`, `block_template`, `name`, `owner_managed`, and `values__<field>`.
The last filter compares top-level stored values as text, for example `{values__vlan: "100"}`.
