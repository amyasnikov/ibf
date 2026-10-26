---
title: "Block validation"
weight: 1
---

# Block validation with JavaScript

A template can attach a JavaScript file from a team-owned data source. The API runs it during block creation and
updates, after basic name/field validation and reference checks. It then checks field values again and rejects
block dependency cycles. A diff is a Terraform operation, not a rerun of this custom validator.

## Contract

Define a top-level synchronous function:

```javascript
function validate(block, context) {
  if (!Number.isInteger(block.values.vlan)) {
    return "VLAN must be an integer";
  }
}
```

A falsy result, including `undefined`, `null`, or `false`, accepts the block. Any truthy result rejects it using its
string representation; return a useful message rather than `true`. A thrown exception also rejects the operation.

| Object | Available data |
| --- | --- |
| `block` | `iD`, `name`, `template`, `scope`, `infra`, and `values`. |
| `block.template`, `block.scope`, `block.infra` | Links with `iD` and `name`. |
| `block.values` | Values keyed by declared form-field names. |
| `context.userContext` | The template's configured user-context object. |
| `context.client.get` | Internal read client; see its [reference](../validation-api-client/). |

The current Goja property mapper exposes Go `ID` fields as `iD`, not the REST JSON spelling `id`.
Use `block.iD`, `block.scope.iD`, `block.infra.iD`, and `block.template.iD` when reading IDs.

The validator can mutate `block.name` and `block.values`; those are copied back. Do not try to move a block by
changing its ID, scope, infra, or template link. Keep `values` an object and use declared fields: unknown value keys are
removed by subsequent field validation.

## Validate input and compute an internal field

Use this form schema:

```json
[
  {"name": "vlan", "type": "number", "mode": "required", "min": 100, "max": 250},
  {"name": "description", "type": "string", "mode": "required"},
  {"name": "resource_name", "type": "string", "mode": "internal"}
]
```

Set **Validator user context** to:

```json
{"name_prefix": "sandbox"}
```

Store `validators/network.js` in the source and select it on the template:

```javascript
function validate(block, context) {
  if (!Number.isInteger(block.values.vlan)) {
    return "VLAN must be an integer";
  }
  if (block.values.description.trim().length < 5) {
    return "Description must contain at least five non-padding characters";
  }
  var prefix = context.userContext.name_prefix;
  if (typeof prefix !== "string" || !prefix) {
    return "The template owner must configure name_prefix";
  }
  block.values.resource_name = prefix + "-" + block.name;
}
```

The field bounds already reject values outside 100–250; the script adds the integer rule. Required inputs must be
present before the script runs. Computed fields therefore use `internal`, not a required field the script hopes to
fill later. The module must accept `resource_name` if this field is to be passed as an input.

## Check another block through the internal client

For the same schema, this validator rejects a VLAN already stored on another block in the scope:

```javascript
function validate(block, context) {
  if (!Number.isInteger(block.values.vlan)) {
    return "VLAN must be an integer";
  }
  var answer = context.client.get("/api/v1/infras/" + block.infra.iD + "/blocks", {
    scope: block.scope.iD,
    values__vlan: String(block.values.vlan),
    page: 1,
    size: 2
  });
  if (!answer.ok) {
    return "Cannot check VLAN availability: " + answer.data.detail;
  }
  var conflict = answer.data.items.some(function (other) {
    return other.iD !== block.iD;
  });
  if (conflict) {
    return "Another block in this scope already uses that VLAN";
  }
}
```

The query matches all templates containing that stored value. Add a `block_template` filter if uniqueness should
apply only within one template. Two results are sufficient to detect another matching block even when the current
block is itself one result. New blocks have no saved ID; updates exclude their own ID.

This is a check against currently committed records, not a database uniqueness constraint or resource reservation.
Concurrent requests can both pass it. Use infrastructure/provider safeguards for requirements needing strict
concurrency guarantees.

## Runtime and troubleshooting

The runtime is Goja, not Node.js or a browser. No `require`, Node filesystem API, or browser `fetch` is supplied.
Use the internal client for supported application reads. Each execution uses a fresh runtime and a one-second
JavaScript execution limit; do not use unbounded loops or depend on variables surviving between saves.

Saving a validator file or template checks that the code loads and defines `validate`; it does not run sample blocks.
A missing referenced file may appear as a template warning, but block validation fails until it is available.
Synchronize Git sources before testing changes. Test accepted inputs, rejected inputs, and an edit of an existing
block, then calculate a diff to verify the generated module configuration.
