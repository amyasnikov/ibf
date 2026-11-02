---
title: "Deduplicators"
weight: 3
---

# Deduplicators

Two scopes in one infrastructure can each contain a block named `checkout`. If the module creates an external resource
from that name, the two scopes collide. A deduplicator is a short value that each scope has. The module adds it to the
names it creates, so each scope's resources get different names.

Separate Terraform states do not prevent this. Each state only knows its own resources.

## Settings

| Where | Field | Purpose |
| --- | --- | --- |
| Infrastructure | **Deduplicator length** (`dedup_length`) | Every scope's deduplicator must have exactly this length. Allowed values: 1 to 5. |
| Scope | **Deduplicator** (`deduplicator`) | Must be unique within the infrastructure and match the length above. |
| Block template | A field with `type: context` | Receives the scope's deduplicator and the block's name. |

The context field's name becomes the module input name. With a field named `ctx`, the module receives
`ctx.deduplicator` and `ctx.block_name`. Users never enter these values. See the
[context field reference](../../preparing-infrastructure/form-fields/#context).

## Example: DNS names per scope

This example uses the DNS provider from the [quick start](../../getting-started/quick-start/).

1. Set **Deduplicator length** to `3` on the infrastructure.
2. Create scopes `development` with deduplicator `dev`, and `production` with `prd`. Set the DNS provider as the
   default provider in both.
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

4. Create a block template that points to that data source and module path, with these form fields:

```json
[
  {"name": "ctx", "type": "context", "mode": "internal"},
  {"name": "addresses", "type": "array", "mode": "required", "item_schema": {"type": "string"}}
]
```

5. Create a block named `checkout` in each scope, with the IPv4 addresses you want.

The development block's module receives this context:

```hcl
ctx = {
  block_name   = "checkout"
  deduplicator = "dev"
}
```

| Scope | Block name | Deduplicator | DNS name |
| --- | --- | --- | --- |
| development | checkout | dev | checkout-dev.example.com |
| production | checkout | prd | checkout-prd.example.com |

Calculate a diff in each scope and review it before you apply. The Terraform resource label `record` can stay the same;
only the external name needs the deduplicator.

## Choose and change deduplicators

- Pick values that fit the naming rules of the external service. Infrabuf checks the length and uniqueness within an
  infrastructure, but not the service's character or total-length limits.
- Deduplicators can repeat across infrastructures. If two infrastructures create names in the same namespace, add
  another distinguishing part in the module.
- Every block in a scope receives the same deduplicator. If one module creates several resources with the same
  naming pattern, add a suffix for each in the module.
- Changing a scope's deduplicator, or a block's name, changes the names the module creates. The next diff may rename or
  replace resources. Review it before you apply.
