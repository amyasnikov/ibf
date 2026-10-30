---
title: "Modules that depend on other modules"
weight: 5
---

# Modules that depend on other modules

A `block` form field converts a selected block ID into a Terraform module-output reference. Both blocks live in the
same scope. Terraform follows that expression to order the dependency; users do not need to copy output values or
apply blocks manually in a chosen order.

## Example modules

These examples use Terraform's built-in `terraform_data` resource and require Terraform 1.4 or later. They store
illustrative network/server data in state without creating cloud resources. They need no external provider type or
configured default provider. See the
[terraform_data reference](https://developer.hashicorp.com/terraform/language/resources/terraform-data).

Store `modules/network/main.tf`:

```hcl
variable "cidr" {
  type = string
}

resource "terraform_data" "network" {
  input = var.cidr
}

output "network" {
  value = {
    id   = terraform_data.network.id
    cidr = terraform_data.network.output
  }
}
```

Store `modules/server/main.tf`:

```hcl
variable "hostname" {
  type = string
}

variable "network_id" {
  type = string
}

resource "terraform_data" "server" {
  input = {
    hostname   = var.hostname
    network_id = var.network_id
  }
}

output "id" {
  value = terraform_data.server.id
}
```

Create template `network` pointing to `modules/network`, with a required string field named `cidr`. Assume its
actual template ID is 20. Create template `server` pointing to `modules/server` with:

```json
[
  {"name": "hostname", "type": "string", "mode": "required"},
  {"name": "network_id", "type": "block", "mode": "required",
   "block_template": 20, "block_accessor": "network.id"}
]
```

Replace 20 with your template ID. The `network_id` field selects a network block, but its module argument is the
selected module's `network.id` output attribute, not the block's database ID.

## Provision the dependent blocks

In a scope with no default provider, create a network block with CIDR `10.0.0.0/24`. Then create a server block with
hostname `app01` and select that network block. If the network's stored name is `networkdev`, the generated server
module receives:

```hcl
network_id = module.networkdev.network.id
```

Calculate a whole-scope diff and review both modules. The network output ID can be unknown until apply; Terraform
still understands the dependency and can create both in one apply. In this example the resources are state-only
objects, so it is useful for learning the relationship without changing a cloud account.

## Accessors and boundaries

`block_accessor` starts at a module output. `network.id` accesses attribute `id` of output `network`; `id` accesses a
simple output named `id`. Every dot-separated segment must be an ASCII identifier. Numeric indexes and bracket
expressions are unsupported. The receiving module's variable type must match the selected output's Terraform value.

References must stay in the same scope. Do not use a block field to link states across scopes; there is no cross-scope
output-reference mechanism in this field type. Pick a block of the intended target template so the expected output
exists.

Template dependencies and block dependencies must not form cycles. A self-reference or circular chain is rejected.
Changing a referenced output can affect every dependent block's next plan. Keep output contracts stable, or update
the dependent templates and blocks together.

## Selected plans and deletion

A targeted server plan can include its network dependency. Conversely, targeting only a network need not reconcile
all downstream changes. Use a whole-scope diff to assess the complete proposal after targeted work.

Before deleting a referenced block, update or remove the dependent blocks; the deletion preview reports references.
Deleting application records does not perform external destruction. Review removals through the normal diff/apply
workflow while preserving the scope's state and required provider configurations.
