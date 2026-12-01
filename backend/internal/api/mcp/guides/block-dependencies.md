# Pass one block's output to another

A block field tells InfraBuffet to pass a selected block's Terraform output as a module input. Create the producing
template first and record its ID. Add a field like this one to the consuming template.

```json
{"name":"network_id","type":"block","mode":"required","block_template":20,"block_accessor":"network.id"}
```

The selected block must exist in the same scope and use template 20. Submit its block ID in
`blocks.create` or `blocks.update`, for example `"values": {"network_id": 41}`. If the selected block is named
`networkdev`, Terraform receives the expression `network_id = module.networkdev.network.id`.

Use the output name directly in `block_accessor`. Enter `id` for an output named `id`, or `network.id` for the `id`
attribute of output `network`. Each segment starts with a letter or underscore and contains letters, digits, or
underscores. The output type must match the receiving Terraform variable. To check a selected block's saved input
values during JavaScript validation, use the [validation API client](ibf://docs/validation-api-client).

Block and template dependencies must be acyclic. Owner-managed blocks can depend only on owner-managed blocks.
A targeted diff includes the target's dependencies. A whole-scope diff shows downstream changes as well.
Deleting a block cascades to its dependent blocks. Run `blocks.delete_preview` to inspect that impact beforehand.
