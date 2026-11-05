---
title: "Permissions reference"
weight: 7
---

# Permissions reference

Find the action you want in the tables below to see who can do it. There is no per-block permission list: access
comes from team membership, infrastructure ownership, and scope grants.

## Roles

| Role | How you get it |
| --- | --- |
| **Superuser** | A user with superuser status. Bypasses all team checks. |
| **Infra owner** | Member of the infrastructure's owning team. |
| **Scope consumer** | Member of the team a scope is granted to. Infra owners have this access automatically. |
| **Data source owner** | Member of the data source's owning team. |
| **Job team member** | Member of a team recorded on the job when it was scheduled. |

A user can belong to several teams. A scope is granted to one consumer team. Data sources used by templates must
belong to the infrastructure's owning team.

## What do I need to…

### Infrastructure and its configuration

| Action | Superuser | Infra owner | Scope consumer | Other |
| --- | :---: | :---: | :---: | --- |
| Create infrastructure | ✓ | | | Member of a team with `allow_create_infra` |
| Edit or delete infrastructure | ✓ | ✓ | | |
| Manage provider types and providers | ✓ | ✓ | | |
| Manage scopes (including grants) | ✓ | ✓ | | |
| Manage templates | ✓ | ✓ | | |

### Blocks, plans, and filters

| Action | Superuser | Infra owner | Scope consumer | Other |
| --- | :---: | :---: | :---: | --- |
| Create, edit, delete blocks | ✓ | ✓ | ✓ | |
| Calculate diff | ✓ | ✓ | ✓ | |
| Import existing resources | ✓ | ✓ | | |
| Apply a reviewed plan | ✓ | ✓ | ✓ | |
| Manage owner saved filters | ✓ | ✓ | | |
| Manage consumer saved filters | ✓ | ✓ | ✓ | |

Grants apply per scope: being a consumer of one scope gives no access to another scope's blocks.

### Data sources

| Action | Superuser | Data source owner | Other |
| --- | :---: | :---: | --- |
| Manage data sources and local files | ✓ | ✓ | |
| Sync Git data sources | ✓ | ✓ | |

### Users, teams, and settings

| Action | Superuser | The user themselves |
| --- | :---: | :---: |
| Create or delete users | ✓ | |
| Change another user's or superuser status | ✓ | |
| Create or manage teams and memberships | ✓ | |
| Change a team's `allow_create_infra` | ✓ | |
| Read or change application settings | ✓ | |
| Change own email or password | | ✓ |

New teams have `allow_create_infra` disabled. Disabling it stops new infrastructure creation but does not remove
the team's ownership of existing infrastructures.

### Jobs

| Action | Superuser | Job team member |
| --- | :---: | :---: |
| View job details | ✓ | ✓ |
| Cancel a job | ✓ | ✓ |
| Preview deletion, delete a job | ✓ | ✓ |

The teams are captured when the job is scheduled, so later grant changes do not change who can access it. You do
not need to be the user who started the job.

### API tokens

| Action | Superuser | Token owner |
| --- | :---: | :---: |
| Create, view, and revoke own tokens | ✓ | ✓ |
| Inspect or manage another user's token metadata | ✓ | |
| Create a token for another user | ✓ | |

A token has its user's current permissions. A read-only token blocks write methods even for a superuser. The
secret value is shown only once, at creation. See [API access](../api-access/).

## What can I see?

Any authenticated user can read some overview data. Everything else needs the access shown.

| Data | Who can read it |
| --- | --- |
| Users, teams, team members | Any authenticated user |
| Infrastructures, scopes, job summaries | Any authenticated user |
| Scope detail, **including stored Terraform state** | Any authenticated user |
| Provider types, providers, templates | Infra owner, or consumer of any scope in that infrastructure |
| Blocks and consumer/owner saved filters of a scope | Scope consumer, infra owner, or superuser |
| Template-wide block list | Infra owner or superuser |
| Data source detail and its files | Data source owner, or consumer of an infrastructure that uses it |
| Team-wide data source list | Data source owner or superuser |
| Job details | Job team member or superuser |

> [!WARNING]
> Scope grants are not a confidentiality boundary for Terraform state: any authenticated user can read
> it. Treat state as sensitive and restrict access to the instance accordingly. Provider responses omit values
> marked secret.

A scope grant also exposes shared providers, templates, and code from referenced data sources, beyond that
scope's own blocks.

## Example

The `platform` team owns an infrastructure and grants scope `development` to the `app` team.

| Action | `platform` | `app` |
| --- | :---: | :---: |
| Manage blocks and apply plans in `development` | ✓ | ✓ |
| Read templates and providers | ✓ | ✓ |
| Change templates and providers | ✓ | |
| Read blocks of `billing` (a scope granted only to another team) | ✓ | |

## Notes

- Saved filters organize lists and never grant access. The default **Mine** views are team-relative filters, not a
  security restriction.
- The validator's internal read client has its own boundaries, described in the
  [validation client reference](../validation-api-client/).
