# ADR 0003: Handle configuration secrets without database encryption

- Status: Accepted
- Date: 2026-09-04

## Context

Provider and block configuration may contain credentials and other secret values. InfraBuffet must prevent API and UI
reads from disclosing those values while still allowing users to create, replace, preserve, clear, and detect configured
secrets.

Encrypting secrets in the application database would require InfraBuffet deployments to provision and manage a separate
encryption key. That requirement conflicts with the goal of keeping deployment simple.

## Decision

Secret values are stored without application-level encryption in the database. Application-level encryption is
postponed and may be added later when the operational cost of key management is justified.

Provider secrets are identified by `x-secret` in the effective provider JSON Schema. The marker may originate in the
schema returned by provider sync or be applied through a provider type's configured `secret_overrides`.

Secret values are omitted from API GET responses. Detail responses expose `defined_secrets`, a sorted list of JSON
Pointers for configured, non-null secrets. The API and UI use this metadata to show whether a secret is configured
without revealing its value.

PATCH requests use these semantics for each secret:

- Omit the secret to preserve its current value.
- Set an optional secret to `null` to clear it.
- Supply a new value to replace its current value.

Block template string fields marked as `secret` follow the same read, update, and presence-reporting behavior.

Block audit patches are computed from temporary snapshots with template-marked secret values omitted. Only changed
non-secret fields are persisted, using JSON Patch operations with old values. Secret creation, replacement, and clearing
are recorded only as `secret_changes` JSON Pointer paths; neither secret contents nor hashes enter the audit table.
Audit lists expose metadata only. Detail access requires current membership in a recorded reader team;
superusers bypass this check.
Import/apply audit entries contain selected scheduling parameters, not job logs/output, state, or plan digests.

## Consequences

- InfraBuffet does not require a separate encryption key to start or run.
- Database contents and backups can contain plaintext secrets and must be protected accordingly.
- API clients cannot retrieve a stored secret after writing it, but can determine whether it is configured.
- Clients must send `null`, rather than omit a field, when they intend to clear an optional secret.
- Adding application-level database encryption later requires a key-management and data-migration design.

## Alternatives considered

### Encrypt secret values in the application database

Postponed because it requires provisioning, distributing, rotating, and recovering an encryption key. This adds a
mandatory deployment dependency that is not justified by the current deployment goals.
