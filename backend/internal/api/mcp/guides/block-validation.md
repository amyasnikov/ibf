# Validate block values with JavaScript

A template can run JavaScript on block creation and update. Use it for rules involving several values, to inspect
saved records, or to compute internal fields. A diff or apply uses saved values.

Store the script in a team data source. Attach it through the template's `validator` object.

```json
{
  "type": "javascript",
  "data_source": 1,
  "path": "validate.js",
  "user_context": {"name_prefix": "test"}
}
```

On PATCH, omit `validator` to retain the current configuration or pass null to clear it. Saving a configuration
checks that the file loads and defines `validate`. A missing validator file can appear as a template warning and will
prevent block saves. Sync a Git data source before testing a changed script.

## Function contract

Define a synchronous top-level `validate(block, context)` function. Return nothing or a falsy value such as
`null` to accept the block. Return an explanatory string or throw an error to reject it.

| Input | Meaning |
| --- | --- |
| `block.id` | The block ID, or 0 on create. |
| `block.name` | The proposed name. |
| `block.values` | Field values keyed by name, including this block's secret values. |
| `block.scope`, `block.template`, `block.infra` | Links with `id` and `name`. |
| `context.userContext` | The configured `user_context` object. |
| `context.client.get(path, query)` | Read-only access to supported InfraBuffet records. |

InfraBuffet checks names, values, and referenced-record existence before calling the script. It accepts mutations to
`block.name` and `block.values`, checks them again, and checks reference types, owner-managed relationships, and cycles
before saving. Declare computed inputs as internal and keep `block.values` an object.

This example sets a computed `bridge_name` and rejects a reserved VLAN.

```javascript
function validate(block, context) {
  if (block.values.vlan === 200) return "VLAN 200 is reserved";
  var prefix = context.userContext.name_prefix;
  if (!prefix) return "Configure name_prefix on the template";
  block.values.bridge_name = prefix + "-" + block.name;  // bridge_name is a field with mode=internal
  return null;
}
```

The script runs in Goja with a one-second limit. Use the
[validation API client](ibf://docs/validation-api-client) for reads.

## Test a validator

In a test scope, use `blocks.create` with `scope`, `block_template`, `name`, and `values`. Try values that should be
accepted and rejected. Inspect rejected save errors. Read an accepted block with `blocks.get` to check computed fields.
Use `blocks.update` for edit-specific behavior. Preview deletion before removing accepted test blocks.
