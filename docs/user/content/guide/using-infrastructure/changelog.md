---
title: "Changelogs"
weight: 5
---

# Changelogs

A changelog records each saved change to infrastructure: who made it, when, what changed, and which workflow ran.
Use it to answer questions like "who changed this VLAN?" or "which apply changed this scope?".

Every entity page has its own changelog. Superusers can search the full history in the **Audit Log**.

The changelog keeps entries after an object is renamed or deleted. It never shows secret values.

## Entry types

Each entry has one action:

| Action | Recorded when |
| --- | --- |
| **Created** | An infra, scope, block template, provider type, provider, block, data source, or data file is created. |
| **Updated** | An entity is edited and saved. |
| **Deleted** | An entity is deleted. Objects removed with it are listed under **Also deleted**. |
| **Executed** | A workflow is scheduled: an apply, an import, a provider type schema sync, or a data source sync. |

### Recorded fields

| Entity | Recorded fields |
| --- | --- |
| Infra | Name, description, executable, type, deduplication length, owner team. |
| Scope | Name, infra, deduplicator, granted team, default provider. |
| Block template | Name, form fields, IaC module (data source and path), validator. |
| Provider type | Name, link, version, secret overrides. |
| Provider | Name, provider type, values (except secret values). |
| Block | Name, scope, template, values (except secret values), ownership. |
| Data source | Name, type, type values (except the password). |
| Data file | Path and checksum. |

### Not recorded

These do not create entries:

- Calculating a diff. Applying the reviewed plan does create an entry.
- Automatic status changes, such as a block moving from **New** to **Applied** after an apply. The apply entry is the
  record of that change.
- Terraform state. Workflows calculate it, so users never edit it directly.
- Schema syncs that start automatically when a provider type is created or its version changes. The create or update
  entry covers them.
- Files that a Git data source sync adds, changes, or removes. The sync entry covers them.
- Cancelled jobs.
- Changes to users, teams, and API tokens.

## Where to find changelogs

Changelogs are tabs on the entity page. A disabled tab means your role can't read it. Hover over the tab to see why.

| Changelog | Where to open it | Who can open it |
| --- | --- | --- |
| Scope | Scope page, **Changelog** tab | Anyone who can read the scope's blocks: consumers, owners, superusers. |
| Block | Block dialog, **Changelog** tab | The same users as the scope changelog. |
| Infra | Infra page, **Changelog** tab | Owner team members and superusers. |
| Block template, provider type, provider | Entity page, **Changelog** tab | Owner team members and superusers. |
| Data source | Data source page, **Changelog** tab | Owning team members and superusers. |
| Data file | File page, **Changelog** tab | Owning team members and superusers. |
| Team | **Admin** > **Teams** > team page, **Changelog** tab | Team members and superusers. |
| Profile | **Profile** > **Changelog** tab | Your own changes. |
| User | **Admin** > **Users** > user page, **Changelog** tab | That user and superusers. |
| Audit Log | **Audit** > **Audit Log** | Superusers only. |

Data files in a Git data source have no changelog tab, because only syncs change them. Open the data source's changelog
instead.

What each changelog covers:

- **Scope:** block changes, and the scope's apply and import runs.
- **Infra:** the infra and everything under it (scopes, blocks, block templates, providers, provider types), plus
  apply, import, and provider type schema sync runs.
- **Data source:** the source itself, manual file changes, and sync runs.

### Search and filters

The Audit Log and the scope, infra, data source, team, and user changelogs have **Search** and **Filters**.

Search matches object, actor, workflow, and context names. It does not search field values.

Filters narrow the list. The available filters depend on the changelog:

| Filter | Matches |
| --- | --- |
| **Action** | Created, Updated, Deleted, or Executed. |
| **Object types** | Entity types, such as Block, Provider, or Data file. |
| **Actors** | Users who made the change. User changelogs do not offer this filter. |
| **Workflows** | Apply planned, do import, provider type schema sync, or datasource sync. |
| **Job IDs** | Entries linked to the job IDs you enter, separated by commas or spaces. |
| **Created after** and **Created before** | A time range. |
| **Context** | Team, infra, or scope. Only the Audit Log and user changelogs offer this filter. |

Enter dates as `YYYY-MM-DD HH:mm` in 24-hour local time. A date alone means 00:00 for **Created after** and 23:59 for
**Created before**.

## Access to entries

What you can open depends on whether the object still exists:

- **Existing object:** you need current access to the object the entry belongs to.
- **Deleted object:** you can open its entries if you belong to a team recorded with the entry:
  - Block changes: the scope's owner and consumer teams.
  - Data source and data file changes: the data source's owning team.
- **Superusers** can open every entry.

## Deleted objects and missing links

Deleting an object does not remove its entries. Links to the deleted object, its scope, its actor, or its
job are removed, so the entry shows the name recorded at the time of the change.

- A block entry whose scope was deleted falls back to the infra as its context. If no context remains, the entry shows
  none.
- Entries without a context do not match the **Context** filter. They still appear in the Audit Log, and search still
  finds them by object, actor, or job name.
- A deletion creates one entry for the whole operation. The objects it removed do not get their own entries. Their
  field values are not kept, so cascaded objects show only their name and ID under **Also deleted**.

## Limits

- Audit entries are never deleted automatically, and no retention period is configured yet. History grows with every
  change.
- Search does not look inside changes. To find a value that changed, open the entity's entries and read the
  **Changes** section.
- Field values of cascade-deleted objects are not kept.
- Secret values never appear in the changelog. A changed secret shows only that it changed.
