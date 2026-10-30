---
title: "Deduplicators"
weight: 3
---

# Deduplicators

A deduplicator separates resource names between scopes. Module authors can include it in the any params that must stay
unique across all the infra.

For example, development and production scopes can each contain a block named `checkout`. A DNS module can combine
the block name with the scope's deduplicator to create `checkout-dev.example.com` and `checkout-prd.example.com`.
Separate Terraform states alone do not prevent two scopes from trying to create the same external resource name.

## Fields involved

| Where | Field | Purpose |
| --- | --- | --- |
| Infrastructure | **Deduplication → Length** (`dedup_length`) | Exact scope deduplicator length, from 1 to 5. |
| Scope | **Deduplicator** (`deduplicator`) | Value unique within the infrastructure, with exactly that length. |
| Block template | Form field with `type: context` | Passes the scope deduplicator and block name to the module. |

The context field's name determines the Terraform input name. With a field named `ctx`, the module receives
`ctx.deduplicator` and `ctx.block_name`. Consumers do not enter either context value in the block form.
See the [context field reference]({{< relref "form-fields.md#context" >}}) for its schema rules.

## Example: DNS names separated by scope

Use the DNS provider and server setup from the [quick start]({{< relref "quick-start.md" >}}).
This example uses a separate module and template that derive the DNS name from context.

1. Set the infrastructure's **Deduplication → Length** to `3`.
2. Create scopes named `development` and `production`, with deduplicators `dev` and `prd` respectively.
   Select the configured DNS provider as the default provider in both scopes.
3. In a data source owned by the infrastructure's team, add `modules/scoped-dns-record/main.tf`:

```hcl
terraform {
  required_providers {
    dns = {
      source  = "hashicorp/dns"
      version = "3.6.2"
    }
  }
}

variable "ctx" {
  type = object({
    block_name   = string
    deduplicator = string
  })
}

variable "addresses" {
  type = list(string)
}

resource "dns_a_record_set" "record" {
  zone      = "example.com."
  name      = "${var.ctx.block_name}-${var.ctx.deduplicator}"
  addresses = var.addresses
  ttl       = 300
}
```

Create a block template pointing to that data source and module path, with these form fields:

```json
[
  {"name": "ctx", "type": "context", "mode": "internal"},
  {"name": "addresses", "type": "array", "mode": "required", "item_schema": {"type": "string"}}
]
```

Create a block named `checkout` from this template in each scope, supplying the desired IPv4 addresses.
Infrabuf passes the following context to the development block's module:

```hcl
ctx = {
  block_name   = "checkout"
  deduplicator = "dev"
}
```

The resulting names are:

| Scope | Block name | Deduplicator | DNS name |
| --- | --- | --- | --- |
| development | checkout | dev | checkout-dev.example.com |
| production | checkout | prd | checkout-prd.example.com |

Calculate and review a diff in each scope, then apply it to create the records.
The Terraform resource label `record` can stay the same: the external DNS name is what needs the deduplicator.

## Choosing and changing deduplicators

Choose values that fit the naming rules of the resources your modules create. Infrabuf checks length and uniqueness
within an infrastructure; module authors must account for the external service's character and total-length limits.
Deduplicators may repeat across different infrastructures, so include another distinguishing value if their resources
share a naming namespace.

All blocks in a scope receive the same deduplicator. Combine it with the block name, and add a resource-specific
suffix when a module creates several resources in the same namespace. Infrabuf supplies the context; each module
must use it in its naming logic.

Treat deduplicators as part of resource naming. Changing a scope's deduplicator changes the context supplied to all
its modules on future plans and may rename or replace resources. Changing a block's name can have similar effects.
Review a fresh diff before applying either change.
