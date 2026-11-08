# Providing infrastructure

1. Create or select the owning team and an infra. The infra selects the IaC executable and type.
2. Add team data sources and files as needed, then schedule data-source sync and poll its job.
3. Register provider types in the infra and schedule schema sync. Poll the job before using new schemas.
4. Create providers and block templates. Templates may reference data files for IaC and validation.
5. Create a scope within the infra. Set its default provider and optionally grant it to a consumer team.
6. Create owner-managed blocks where appropriate, calculate a diff, and review the resulting job. Execute
   `scopes.applyplanned` only after the user explicitly approves applying that exact plan; it can change or destroy
   real infrastructure.

Use delete-preview operations before destructive deletes. They report relationships that block deletion. Service
authorization still applies to every operation; preparing objects does not bypass team ownership rules.
