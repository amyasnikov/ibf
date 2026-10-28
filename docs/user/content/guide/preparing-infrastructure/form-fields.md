---
title: "Form field reference"
weight: 6
---

# Form fields reference

Form fields describe the consumer's form and how its values become Terraform module arguments or bindings.
The schema is an array of field objects. Every field has a unique ASCII identifier `name`, a `type`, and a `mode`.
Names start with a letter or `_`, then contain letters, digits, or `_`.

## Common properties and modes

| Property | Meaning |
| --- | --- |
| `name` | Stored value key, except for `context`. For ordinary, block, and `context` fields, the module input name. |
| `type` | `string`, `number`, `boolean`, `object`, `array`, `provider`, `block`, or `context`. |
| `mode` | `required`, `optional`, or `internal`. |
| `verbose_name` | Optional display label. |
| `description` | Optional explanation for the user. |

`required` rejects a missing/null value, and a required string also rejects `""`. A required boolean accepts `false`;
a required number accepts `0` unless its bounds exclude it. `optional` permits missing/null values.
`internal` is shown as locked in the form and can be computed by a validator. It is not a secrecy setting.

The API validates required values before running JavaScript, so a validator cannot supply a missing required field.
Declare computed values as internal instead.

## String

```json
{"name": "environment", "type": "string", "mode": "required",
 "choices": ["development", "production"], "default": "development"}
```

Additional properties: `default` (string), `choices` (unique nonempty strings), `regex` (Go regular expression), and
`secret` (boolean). `choices` and `regex` are mutually exclusive. A default must be one of the configured choices.
Use anchors such as `^[a-z][a-z0-9-]*$` to validate an entire string; an unanchored regex can match a substring.
Internal strings cannot declare choices or regex constraints.

Secret values are masked in ordinary responses. Omitting an existing secret while updating values preserves it;
explicit `null` clears it. A blank string is an explicit value, subject to the field's constraints. Secrets can still
be passed to Terraform; treat state and operational data accordingly.

## Number and boolean

```json
[
  {"name": "vlan", "type": "number", "mode": "required", "min": 100, "max": 250},
  {"name": "enabled", "type": "boolean", "mode": "optional", "default": true}
]
```

Numbers support inclusive `min` and `max` bounds and a numeric `default`. Bounds must be consistent, and a default
must lie inside them. Numbers can be fractional: use [JavaScript validation](../../advanced/block-validation/)
when an integer is required. Internal numbers cannot declare bounds. Booleans support only a boolean default.

Defaults are used when rendering a missing ordinary value for Terraform; they need not appear in stored block values.
A required value must still be submitted even if the field has a default. With no value or default, an optional
ordinary field is omitted from the module arguments, allowing the Terraform variable's own default to apply.

## Object and array

Objects group scalar fields under one value. Their `schema` must contain at least one subfield:

```json
{
  "name": "settings",
  "type": "object",
  "mode": "required",
  "schema": [
    {"name": "region", "type": "string", "mode": "required"},
    {"name": "enabled", "type": "boolean", "mode": "optional"}
  ]
}
```

The corresponding Block value is a JSON object, such as `{"settings":{"region":"eu-west-1","enabled":true}}`.
A required object must be non-null and contain at least one property; its required subfields must also be supplied.

Arrays describe their items in `item_schema`, an object whose `type` is `string`, `number`, `boolean`, or `object`. Items
cannot set `name`, `mode`, or `default`, but can carry the type's constraints (`choices`, `regex`, `min`, `max`).
Object items require a non-empty `schema` list of subfields:

```json
{
  "name": "instances",
  "type": "array",
  "mode": "optional",
  "item_schema": {
    "type": "object",
    "schema": [
      {"name": "name", "type": "string", "mode": "required"},
      {"name": "enabled", "type": "boolean", "mode": "optional"}
    ]
  }
}
```

Array values are ordered JSON arrays. A required array must be non-null and contain at least one item; optional arrays
may be empty (`[]`). Object and array subfields support only string, number, and boolean types with `required` or
`optional` modes. They cannot be internal, secret, provider, block, context, or further nested container fields.

## Provider

```json
{"name": "target_provider", "type": "provider", "mode": "required",
 "provider_type": 10, "provider_alias": "west"}
```

Replace `10` with the provider type ID. The block value is a positive configured-provider ID from the same
infrastructure. Choose an instance of the indicated type. `provider_alias` is the alias expected by the child module;
it may be empty for the unaliased configuration, otherwise it follows the ASCII identifier rule.

This field creates a Terraform provider mapping; it does not pass `target_provider` as a module variable.
Provider fields have no defaults. See [multiple providers](../../advanced/multiple-providers/) for a complete module.

## Block

```json
{"name": "network_id", "type": "block", "mode": "required",
 "block_template": 20, "block_accessor": "network.id"}
```

Replace `20` with the target template ID. The block value is a positive block ID in the same scope. Select a block
of the intended template. The input becomes an expression referring to that block's output, for example
`module.networkdev.network.id`; Terraform orders the dependency.

`block_accessor` is required and consists of dot-separated ASCII identifiers. It can address an output and nested
attributes, but cannot contain brackets, numeric indexes, empty segments, or leading/trailing dots. Block fields have
no defaults. Template and block dependencies must be acyclic. See [module
dependencies](../../advanced/module-dependencies/).

## Context

A `context` field gives the module information about the block without asking the consumer for a value. It does not
appear in the generated form. The web UI suggests the name `ctx`, but any valid name works:

```json
{"name": "ctx", "type": "context", "mode": "internal"}
```

Infrabuf passes an object to the module input named like the field. The object has two attributes:

- `block_name`: the stored name of the block.
- `deduplicator`: the deduplicator of the block's scope.

A matching Terraform variable declares both attributes:

```hcl
variable "ctx" {
  type = object({
    block_name   = string
    deduplicator = string
  })
}
```

A template can declare at most one context field. Its `mode` must be `internal` when set, and it cannot have a
`verbose_name` or `description`. Context values are never stored: a submitted value is ignored. Context fields are
top-level only and cannot appear inside object or array schemas.

## Updating values

Only declared field names survive block validation. A submitted `values` object replaces ordinary values: omitting an
ordinary key leaves it missing/null, while omitted existing secrets are preserved. Omitting `values` entirely from a
PATCH leaves values unchanged. Submit JSON numbers, booleans, and relation IDs with their actual types, not strings.
