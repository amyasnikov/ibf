---
title: "Modules with multiple providers"
weight: 4
---

# Modules with multiple providers

A module may need more than one provider configuration, for example two regions or two different providers. A template
can declare one provider field for each. Each field binds a configured provider to a provider name inside the module,
and optionally to an alias.

## Example: two configurations of one provider type

This example uses the `random` provider, which needs no credentials. Create a provider type `random` with source
`hashicorp/random` and version `3.6.3`, and sync its schema. Create two providers, `random-east` and `random-west`, with
empty configuration objects. This example assumes the provider type has ID 10 and the providers have IDs 41 and 42.
Replace these with your IDs.

Store `modules/dual_names/main.tf`:

```hcl
terraform {
  required_providers {
    random = {
      source                = "hashicorp/random"
      version               = "3.6.3"
      configuration_aliases = [random.east, random.west]
    }
  }
}

variable "prefix" {
  type = string
}

resource "random_pet" "east" {
  provider = random.east
  prefix   = var.prefix
  length   = 2
}

resource "random_pet" "west" {
  provider = random.west
  prefix   = var.prefix
  length   = 2
}

output "names" {
  value = { east = random_pet.east.id, west = random_pet.west.id }
}
```

The module declares the aliases in `configuration_aliases`, but it does not declare the configured providers. Infrabuf
supplies those from the infrastructure's providers.

Create a template for that module with these fields:

```json
[
  {"name": "prefix", "type": "string", "mode": "required"},
  {"name": "east_provider", "type": "provider", "mode": "required",
   "provider_type": 10, "provider_alias": "east"},
  {"name": "west_provider", "type": "provider", "mode": "required",
   "provider_type": 10, "provider_alias": "west"}
]
```

A block for this template supplies:

```json
{"prefix": "demo", "east_provider": 41, "west_provider": 42}
```

`prefix` reaches the module as a normal input. The providers become this mapping:

```hcl
providers = {
  random.east = random.random-east
  random.west = random.random-west
}
```

The left side is the module's alias. The right side is the configured provider in Infrabuf. The form keys
`east_provider` and `west_provider` are not module variables.

## Rules

- Each provider field needs a `provider_type` ID. Set `provider_alias` only when the module declares an aliased
  provider. For an unaliased provider, leave it empty.
- The provider name the module uses must match the provider type's name, such as `aws`. The module's source and
  version must be compatible with the provider type's version.
- Infrabuf checks that the selected provider exists in the same infrastructure. It does not check that the provider's
  type matches `provider_type`. A wrong choice only shows up in Terraform, so check the diff.
- An empty optional provider field adds no binding. Make a field required if the module needs that binding.
- Once a block has any provider binding, Infrabuf stops adding the scope's default provider to it. Bind every provider
  the module needs, including an unaliased one.

## Review and maintain

- Check each binding in the diff. Similar names do not prove that the right account or region is selected.
- Changing a selection or an alias affects future plans, and may affect existing resources.
- Infrabuf keeps the providers recorded in a scope's state configured. Terraform can then refresh and destroy those
  resources after the block that used them is removed. Keep such a provider until its resources are gone. See
  [provider lifecycle](../../preparing-infrastructure/providers/).
