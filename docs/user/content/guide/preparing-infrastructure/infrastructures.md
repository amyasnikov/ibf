---
title: "Infrastructures"
weight: 1
---

# Infrastructures

An infrastructure groups provider types, configured providers, block templates, and scopes under one owning team.
Each scope has its own Terraform state; the infrastructure supplies the shared configuration.

## Create an infrastructure

Open **Provide**, create an infrastructure, and choose its owning team. Your team must have permission to create
infrastructures; a superuser can manage this setting. Membership in the owning team grants owner access.

| Setting | Meaning |
| --- | --- |
| Name | Display name, 1–255 characters. |
| Description | Optional explanation of the infrastructure's purpose. |
| Type | `terraform`, the currently supported integration. |
| Executable | Normalized absolute POSIX path, such as `/usr/bin/terraform`. |
| Deduplicator length | Scope deduplicators must have exactly this many characters; allowed length is 1–5. |
| Deduplicator position | Add the scope deduplicator before or after each block name. |

The executable must exist and be executable on every worker that handles this infrastructure. A relative name such as
`terraform`, a path containing backslashes, or an unnormalized path such as `/usr/bin/../bin/terraform` is rejected.
Saving the infrastructure does not install or run the executable; a later job can still fail if it is unavailable.

## Prepare it for use

Create the [data sources](../data-sources/), [providers](../providers/), [templates](../block-templates/), and
[scopes](../scopes/) that consumers need. Data sources belong to teams and may be shared between infrastructures
owned by the same team; they are not children of an individual infrastructure.

Use separate infrastructures when teams need independent ownership or different shared tooling. Use separate scopes
when the same owner configuration should serve independent Terraform states or consumer teams.

## Change or remove it

Changing the executable or shared configuration affects future jobs. Changing naming settings can change generated
Terraform module addresses, so review a fresh diff before applying anything.

Deletion previews identify related records and blockers. Deleting application records is not a Terraform destroy:
do not remove an infrastructure or its scopes as a way to decommission live resources. First complete and verify the
resource removal through [diff and apply](../../using-infrastructure/provision-diff-apply/), and retain the state
until the resources no longer need management.
