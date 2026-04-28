# Block relations

Blocks can depend on other blocks and providers.

To model and validate that, we need block templates to be able to depend on other block templates and provider types respectively.

BlockTemplate has a field called form_fields.
Here is the example of this field been filled with all possible field types:

```json
[
    {
        "name": "simple_string",
        "verbose_name": "Simple String Field",
        "type": "string"
    },
    {
        "name": "simple_numeric",
        "verbose_name": "Simple Optional Numeric Field",
        "type": "number",
        "optional": true,
        "default": 100
    },
    {
        "name": "simple_boolean",
        "verbose_name": "Simple Boolean Field",
        "type": "boolean"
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
        "block_accessor": "$.values.some_var" // optional, by default is equal to the name of the block. Means actual value to be pasted into IaC values.
    }

    // multi_provider and multi_block are possible but are subjects to future improvements
]
```

and block values matching this form

```json
{
    "simple_string": "abc",
    "simple_numeric": 10,
    "simple_boolean": false,
    "sample_provider": 41,  // Provider ID, provider type of this provider must have id=10
    "sample_block_relation": 56  // Block ID, block template of this block must have id=123
}
```

## How final IaC values are calculated

Here is the algorithm:

1. simple types are passed as is
2. Providers are resolved via DB and stored separately
3. Blocks are resolved via DB and accesof field and finally added to the values from p.1
4. Both values and providers go through block template validation. This validation may alter any data.
5. Final values are passed to the infra backend (e.g. terraform)


## Deletions and DB integrity

To keep db integrity and avoid references to non-existent objects DynamicRelations table is introduced. It is populated each time the following entities get created/updated
1. Block template with reference to provider type
2. Block template with reference to another block
3. Block with reference to provider
4. BLock with refence to another block
