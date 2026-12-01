# Keep resource names distinct across scopes

Use the scope deduplicator with the block name to build names for resources that share a namespace across scopes inside
the same infra.
A block name is unique within its scope, and a deduplicator is unique within its infrastructure.

- Set `dedup_length` on the infrastructure to an integer from 1 through 5.
- Set `deduplicator` on each scope to a unique value of that exact length.
- Add a context field to the block template, such as `{"name":"ctx","type":"context","mode":"internal"}`.
  InfraBuffet fills it automatically with `block_name` and `deduplicator`.

Declare a Terraform object variable with those two string attributes. For example, a module can use
`"${var.ctx.block_name}-${var.ctx.deduplicator}"` as a unique resource name. Choose a naming format that preserves both
parts and fits the target system's constraints.

A JavaScript lookup alone cannot prevent races between concurrent saves, but using this technique with name and deduplicator
can give a DB-backed guarantee of uniqueness of names within an infra.

A scope deduplicator change affects any resource name derived from it. Review a diff before applying a change.
