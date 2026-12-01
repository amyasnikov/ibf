# Bind multiple providers to a block

Use one provider field for each configuration a module needs. The `provider_type` identifies the provider type;
`provider_alias` is the alias declared by the module. For an unaliased provider, omit `provider_alias`.

Suppose provider type 10 is `random`, and providers 41 and 42 are `random-east` and `random-west`. Create both
providers after the type's automatic schema sync completes. Add these fields to the template.

```json
[
  {"name":"east_provider","type":"provider","mode":"required","provider_type":10,"provider_alias":"east"},
  {"name":"west_provider","type":"provider","mode":"required","provider_type":10,"provider_alias":"west"}
]
```

The block sends `"values": {"east_provider": 41, "west_provider": 42}`. Its Terraform module declares
`configuration_aliases = [random.east, random.west]` under `required_providers.random`. InfraBuffet injects the
bindings `random.east = random.random-east` and `random.west = random.random-west`.

InfraBuffet checks that each selected provider belongs to the current infrastructure and has the required type.
An unset optional provider field adds no binding. As soon as a block has any explicit provider binding, declare every
binding the module needs, including any unaliased one. InfraBuffet uses the scope's default provider for a block with
no valued provider fields. If a provider is explicitly defined for a block, the default provider is not supplied for the
terraform module.
