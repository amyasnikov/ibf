# Block template form fields

Set `form_fields` on `blocktemplates.create` or `blocktemplates.update`. Use a JSON array, including `[]` for an
empty form. On PATCH, omit it to retain the schema or supply the complete replacement. Use `blocktemplates.get`
to read the existing schema before editing it.

Each field has a unique `name`, a `type`, and a `mode`. Names start with an ASCII letter or underscore and then
use ASCII letters, digits, or underscores. Optional `verbose_name` and `description` supply labels and help text.

- `required` expects a supplied value before JavaScript validation. `false` and `0` count as values. Required
  strings, objects, and arrays must be nonempty.
- `optional` allows an unset value.
- `internal` lets the validator compute a value. Internal fields are excluded from the editable block form.

| Type | Additional keys and behavior |
| --- | --- |
| `string` | `default`, `choices` (unique nonempty strings), `regex` (Go syntax), and `secret` (boolean). |
| `number` | `default`, inclusive `min` and `max`. Set `float: true` to allow fractional values and constraints. |
| `boolean` | Optional boolean `default`. |
| `object` | A nonempty `schema` array of scalar subfields. |
| `array` | An `item_schema` object with type `string`, `number`, `boolean`, or `object`. |
| `provider` | `provider_type` ID and optional `provider_alias`. Creates a Terraform provider binding. |
| `block` | `block_template` ID and `block_accessor`. The chosen block supplies the named module output. |
| `context` | At most one. Uses `internal` mode and provides `block_name` and `deduplicator`. |

String fields can have choices or a regex. Omit the label and description on a context field.
Object subfields allow scalar types in required or optional mode. Omit `secret` for subfields. An array item
inherits its name and required mode from the array definition and has no default. Specify only its type, any
type-specific constraints, and for objects its `schema`. Internal strings omit choices and regex. Internal numbers
omit min and max. Provider and block fields have no default.

This array of listener settings uses a required numeric subfield.

```json
[
  {
    "name": "listeners",
    "type": "array",
    "mode": "optional",
    "item_schema": {
      "type": "object",
      "schema": [
        {"name": "port", "type": "number", "mode": "required", "min": 1, "max": 65535}
      ]
    }
  }
]
```

With this schema, a block can send `"values": {"listeners": [{"port": 443}, {"port": 80}]}`. For relation fields, send the ID
of the selected block or provider under the field name. Reads omit secret values. Omit an existing secret when
editing to retain it, or send null to clear an optional secret.

Related guides include [block validation](ibf://docs/block-validation),
[block dependencies](ibf://docs/block-dependencies), and [multiple providers](ibf://docs/multiple-providers).
