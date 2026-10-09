---
title: "Modules with multiple providers"
weight: 3
---

# Modules with multiple providers

A template can expose several provider fields. Each field binds a configured provider to the local name and optional
alias expected by the Terraform child module. This supports several provider types or several configurations of one
type.

## Example: two configurations of the same type

This example uses the `random` provider so it needs no cloud credentials. Create and synchronize provider type
`random`, source `hashicorp/random`, version `3.6.3`. Create two configured providers, `random-east` and `random-west`,
with empty configuration objects. Assume their IDs are 41 and 42, and the type ID is 10; replace these IDs in your
setup.

Create `modules/dual_names/main.tf`:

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

The child declares the alias names but does not define configured `provider` blocks. Infrabuf supplies those in the
root configuration. This follows Terraform's
[provider passing contract](https://developer.hashicorp.com/terraform/language/modules/develop/providers).

Create template `dual_names` pointing to that module directory, with:

```json
[
  {"name": "prefix", "type": "string", "mode": "required"},
  {"name": "east_provider", "type": "provider", "mode": "required",
   "provider_type": 10, "provider_alias": "east"},
  {"name": "west_provider", "type": "provider", "mode": "required",
   "provider_type": 10, "provider_alias": "west"}
]
```

A block supplies:

```json
{"prefix": "demo", "east_provider": 41, "west_provider": 42}
```

Infrabuf passes `prefix` as an ordinary module input and generates the equivalent provider mapping:

```hcl
providers = {
  random.east = random.random-east
  random.west = random.random-west
}
```

Here `east`/`west` are child-module aliases; `random-east`/`random-west` are configured-provider names in Infrabuf.
The field names `east_provider` and `west_provider` are form value keys, not Terraform variables.

## Different provider types

Use the same arrangement with one field per required configuration. For an unaliased child provider named `aws`,
choose the `aws` type and leave `provider_alias` empty. For `aws.destination`, set the alias to `destination`.
The module's local provider names must agree with the Infrabuf provider type names, and sources/versions must be
compatible with the module's `required_providers` declarations.

All selected provider instances must belong to the same infrastructure as the template and scope. Once a block has
a valued provider field, Infrabuf does not inject the scope default as another binding. Declare every binding the
module requires explicitly, including any unaliased configuration it uses.

## Review and maintain

Create a block, choose both providers, and calculate a diff before applying. Verify which destination each binding
represents; similar names are not evidence that accounts or regions are correct. Optional empty provider fields
supply no binding, so make required configurations required in the form.

Changing aliases or provider selections affects future plans and may affect existing resource state. Retain the
provider configuration needed to destroy resources before removing it; see
[provider lifecycle](../../preparing-infrastructure/providers/).
