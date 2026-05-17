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
        "mode":"hidden"  // hidden fields are not displayed to the user, but can be filled with functional validation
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
    "sample_provider": 41,  // Provider ID, provider type of this provider must have id=10
    "sample_block_relation": 56  // Block ID, block template of this block must have id=123
}
```

## How final IaC values are calculated

Here is the algorithm:

1. simple types are passed as is
2. Providers are resolved via DB and stored separately
3. Blocks are turned into reference expressions using specific backend. For terraform it will be something like module.block_template_name.accessor_value
4. Both values and providers go through block template functional validation. This validation may alter any data or add new field values (hidden fields exist especially for this case)
5. Final values are passed to the infra backend (e.g. terraform)


## Deletions and DB integrity

To keep db integrity and avoid references to non-existent objects DynamicRelations table is introduced. It is populated each time the following entities get created/updated
1. Block template with reference to provider type
2. Block template with reference to another block template
3. Block with reference to provider
4. BLock with refence to another block


## Functional validation

Infra owners can write custom code in JS to validate the values received from tenants.

Example:

```javascript
function validate(values, context) {
    if !context.relatedProviders[values.provider].startsWith("us-west") {
        return "only providers within us-west regions are allowed"
    }
}
```

1. An infra owner can define validate function with two params - values and context
2. `values` is the object with all block values where field names are keys and field values are values.
3. `context` has a bunch of predefined keys:
    * `userContext` - custom data defined by infra owner.
    * `relatedProviders` - if a field with type Provider were defined for this block template, this field will contain its ID as a key and provider data as a value
    * `relatedBlock` - the same as `relatedProviders` but for block references
4. if validation passes `validate` should return nothing (or any **falsy** value). If validation does not pass `validate` should return an error message as a string.