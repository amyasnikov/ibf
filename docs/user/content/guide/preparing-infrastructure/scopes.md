---
title: "Scopes and access grants"
weight: 4
---

# Scopes and access grants

A scope belongs to one infrastructure, contains blocks, and keeps a separate Terraform state. It can be granted to
one consumer team. The infrastructure's owning team continues to manage the scope and can also use its blocks.

## Create a scope

Open the infrastructure's scopes and create a scope with:

| Setting | Meaning |
| --- | --- |
| Name | 1–255 characters; starts with a letter or `_`, then letters, digits, `_`, or `-`. |
| Deduplicator | Exactly the number of characters configured on the infrastructure. |
| Granted to | Optional consumer team. Without a grant, consumers receive no access through this scope. |
| Default provider | Optional configured provider belonging to the same infrastructure. |

Choose a deduplicator compatible with block naming rules, such as `dev`, rather than punctuation. It is concatenated
directly with a block name; Infrabuf does not insert a separator. For a three-character suffix `dev`, a block entered
as `network` is stored as `networkdev`. With prefix mode it becomes `devnetwork`.

Use separate scopes for independent states, such as development and production. A grant applies to the scope,
not to selected templates or individual blocks. All members of the granted team receive consumer access under the
[permission model](../../advanced/permissions/).

## Default provider

The default is used by blocks whose templates have no valued provider fields. It is not a universal fallback for
missing bindings in a module with explicit provider selections. Leave it unset when modules need no configured
external provider, or when templates supply all bindings themselves.

## Operate a scope

Consumers can create and edit blocks, calculate diffs, and apply reviewed changes. Owners configure the scope and
its shared templates and providers. See [provision → diff → apply](../../using-infrastructure/provision-diff-apply/).

A running scope job locks the scope. Check the linked job before editing or scheduling conflicting work. Closing a
workflow dialog does not cancel the job. Cancellation and recovery are covered in
[jobs](../../using-infrastructure/jobs/).

Changing a deduplicator affects names assigned during block validation and can change Terraform module addresses.
Changing the default provider can redirect future operations. Review a fresh diff after either change.

Removing a grant changes consumer access; it does not remove blocks or resources. Deleting a scope removes application
records, including its state, rather than issuing Terraform destroy. Decommission managed resources first, verify the
result, and preserve a backup before deleting the state that tracks them.
