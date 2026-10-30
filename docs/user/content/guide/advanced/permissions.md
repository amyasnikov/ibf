---
title: "Permissions reference"
weight: 7
---

# Permission model

Permissions are based on users, team membership, infrastructure ownership, and scope grants. There is no separate
per-block permission list. A user may belong to several teams; a superuser bypasses team membership checks.

## Owner and consumer

An infrastructure has one owning team. Its members manage the infrastructure, provider types, providers, scopes,
and templates. A data source has its own owning team; sources used by templates must belong to the infrastructure's
owning team.

A scope can be granted to one consumer team. Its members can manage blocks and run diff/apply in that scope.
The owning team retains that access. A grant does not let consumers edit the scope, provider configuration, or
templates.

| Operation | Required access |
| --- | --- |
| Create infrastructure | Membership in the selected team with `allow_create_infra=true`, or superuser. |
| Edit/delete infrastructure, provider types, providers, scopes, templates | Infrastructure owner or superuser. |
| Manage data sources and local files; sync Git sources | Data source owner or superuser. |
| Create/edit/delete blocks; calculate diff; apply reviewed plan | Scope consumer, infrastructure owner, or superuser. |
| Import existing resources | Infrastructure owner or superuser. |
| Manage owner saved filters | Infrastructure owner or superuser. |
| Manage consumer saved filters | Scope consumer, infrastructure owner, or superuser. |
| Create/manage teams and memberships | Superuser. |
| Create/delete users; change another user or superuser status | Superuser. |
| Change own email/password | The user themselves, subject to account behavior. |
| Read/change application settings | Superuser. |

Only superusers can change a team's `allow_create_infra` setting. New teams default to false. Disabling it prevents
new infrastructure creation; it does not remove the team's ownership of existing infrastructures.

## Read access is broader than write access

Authentication protects the entity API, but several overview reads have no additional team check:

- Users, teams, team members, infrastructures, scopes, and job summaries are available to authenticated users.
- Scope detail includes its stored Terraform state. Scope grants are therefore not a confidentiality boundary for
  state in the current implementation; restrict instance access accordingly and treat state as sensitive.
- Provider types, providers, and templates are readable by owners or any consumer team granted a scope in that
  infrastructure. Provider responses omit marked secret values.
- Blocks and saved filters require access to their specific scope. The template-wide block list requires owner access.
- Source detail and its files can also be read by consumers of an infrastructure referencing that source.
  The team-wide source list requires source-owner access.

A scope grant therefore exposes shared infrastructure metadata and referenced source code beyond that one scope's
block list. Organize teams and infrastructures with those actual read boundaries in mind.

## Jobs and API tokens

Job details, cancellation, deletion previews, and deletion require membership in a job's recorded owner teams or
superuser access. The teams are captured when the job is scheduled, so later grant changes do not rewrite that list.
An actor need not be the user who originally started the job if they belong to an allowed team.

An API token inherits its user's current permissions. A read-only token blocks protected write methods even for a
superuser. Token owners can manage their own tokens; superusers can inspect/manage other users' token metadata and
create tokens for them. Secret token values are returned only at creation.

## Practical example

The `platform` team owns an infrastructure and grants scope `development` to the `app` team. Both teams can manage
blocks and apply plans there. The `app` team can read the shared templates and providers, but only `platform` can
change them. Granting another scope to `billing` does not let `app` read `billing`'s blocks.

Saved filters organize lists and never grant access. The default **Mine** views are team-relative filters, not an
extra security restriction. The validator's internal read client has its own boundaries, documented in the
[validation client reference](../validation-api-client/).
