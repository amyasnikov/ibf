# ADR 0006: Protect providers referenced by infra scope state

- Status: Accepted
- Date: 2026-11-01

## Context

Terraform needs a configuration for every provider recorded in a scope's state. Each resource in state names its
provider, for example `provider["registry.terraform.io/hashicorp/aws"].prod`, where the alias is the InfraBuffet
provider name. Plan and apply fail when such a provider is missing from the rendered `main.tf.json`.

Before this decision, the configuration contained only providers referenced by blocks (block provider fields and the
scope's default provider). Providers could disappear from the configuration while state still referenced them:

1. a provider was renamed, so its alias in state no longer matched;
2. a provider type was deleted, and `ON DELETE CASCADE` removed its providers;
3. a provider was deleted while the scope state still had resources of it;
4. the last block using a provider was deleted, so the provider was no longer rendered and its resources could not
   be destroyed.

## Decision

Provider names are immutable, so case 1 is forbidden. The provider update request accepts only `values`.

Deleting a provider type that has providers is forbidden. The provider type delete preview lists the providers under
`preventing_deletion`, and `DELETE` returns `409 deletion_blocked`. The `ON DELETE CASCADE` on `providers` is replaced
by a plain foreign key, so the database no longer removes providers implicitly.

Each scope records the providers its state uses in the `infra_scope_providers` table. The table is updated together
with the state on every apply, refresh, and import. The providers are derived from the `provider` addresses in state,
and the alias is matched against the scope's providers by name.

- Deleting a provider that is recorded for a scope is blocked by the database, through a foreign key on
  `infra_scope_providers`. The provider delete preview lists those scopes under `preventing_deletion`.
- Rendering `main.tf.json` includes every recorded state provider, in addition to block and default providers. This
  lets Terraform refresh and destroy orphaned resources (case 4).

Foreign keys on `providers.provider_type_id` and `infra_scope_providers.provider_id` are `DEFERRABLE INITIALLY
DEFERRED`, so cascading infra deletes do not fail on ordering. The repository switches them to `IMMEDIATE` before a
provider or provider type delete, so the conflict is reported at delete time and mapped to `deletion_blocked`.

If the state cannot be parsed, the previously recorded providers are kept.

## Consequences

- Terraform configuration always covers the providers that state references, so plan and apply no longer fail on
  missing providers after these operations.
- A provider with resources in state cannot be deleted. Users must apply the scope without the blocks that use the
  provider to destroy those resources first.
- Renaming a provider is no longer possible through the API. Clients that send `name` in a provider update have it
  ignored.
- Provider type deletion requires deleting its providers first. Block templates and blocks that depend on the type are
  still cascade-deleted, as shown in the delete preview.
- The state-provider table must be kept in sync with state on every write path. New code that persists state must go
  through `saveState`.

## Alternatives considered

### Keep the provider config tied to blocks and warn on delete

Rejected because the failure only appears at the next plan or apply, and it can leave resources that cannot be
destroyed.

### Parse the state on every render

Rejected because it does not give the database a way to block deletion. A table makes the constraint enforceable.
