# Block relations

Blocks can depend on other blocks and providers.

To model and validate that, block templates need to be able to depend on other block templates and provider types.

BlockTemplate has a field called form_fields.
Here is the example of this field been filled with all possible field types:

```json
[
    {
        "name": "simple_string",
        "verbose_name": "Simple String Field",
        "type": "string",
        "mode": "required",
    },
    {
        "name": "simple_numeric",
        "verbose_name": "Simple Optional Numeric Field",
        "type": "number",
        "mode": "optional",
        "default": 100
    },
    {
        "name": "simple_boolean",
        "verbose_name": "Simple Boolean Field",
        "type": "boolean",
        "mode":"internal"  // not displayed to the user; functional validation can fill it
    },

    {
        "name": "settings",
        "type": "object",
        "mode": "optional",
        "schema": [
            {"name": "region", "type": "string", "mode": "required"},
            {"name": "enabled", "type": "boolean", "mode": "optional"}
        ]
    },
    {
        "name": "tags",
        "type": "array",
        "mode": "optional",
        "item_schema": {"type": "string"}
    },
    {
        "name": "nodes",
        "type": "array",
        "mode": "optional",
        "item_schema": {
            "type": "object",
            "schema": [
                {"name": "size", "type": "number", "mode": "required"}
            ]
        }
    },

    // most important part: relations

    {
        "name": "sample_provider",
        "type": "provider",
        "provider_type": 10, // Provider Type ID
        "provider_alias": "provider1" // how provider is referenced in Terraform module
    },
    {
        "name": "sample_block_relation",
        "type": "block",
        "block_template": 123,  // Block Template  ID
        "block_accessor": "name"  // module.block123.name for terraform; module output with this name must exist
    }

    // multi_provider and multi_block are possible but are subjects to future improvements
]
```

and block values matching this form

```json
{
    "simple_string": "abc",
    "simple_numeric": 10,
    "settings": {"region": "eu-west-1", "enabled": true},
    "tags": ["app", "private"],
    "nodes": [{"size": 3}],
    "sample_provider": 41,  // Provider ID, provider type of this provider must have id=10
    "sample_block_relation": 56  // Block ID, block template of this block must have id=123
}
```

## How final IaC values are calculated

Here is the algorithm:

1. simple types are passed as is
2. Providers are resolved via DB and stored separately
3. Blocks are turned into reference expressions using a specific backend. For Terraform, this looks like
   `module.block_template_name.accessor_value`.
4. Both values and providers go through block template functional validation.
   This validation may alter data or add values for internal fields.
5. Final values are passed to the infra backend (e.g. terraform)


## Deletions and DB integrity

To keep DB integrity and avoid references to non-existent objects, the DynamicRelations table is introduced. It is
populated each time the following entities are created or updated:
1. Block template with reference to provider type
2. Block template with reference to another block template
3. Block with reference to provider
4. BLock with refence to another block

Block-to-block and block-template-to-block-template dynamic relations must not contain cycles. Updating a block or
block template to depend on an object that already depends on it, directly or indirectly, is rejected during validation.

Deleting a provider that a block depends on, or a block template that a block uses, is rejected with
`deletion_blocked`. Those references are enforced by foreign keys that are not cascaded: `dynamic_relations` to
providers and `blocks` to block templates. Deleting a block still cascades to blocks that depend on it, and deleting a
block template still cascades to dependent block templates that have no blocks.
