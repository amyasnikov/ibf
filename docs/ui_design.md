# InfraBuffet UI Design

This document describes the first frontend design for the current API only.
It is the handoff artifact for frontend development: screen map, workflows,
interaction rules, and component inventory.

## Scope

- Current API only. Secrets, approval modes, branching, multitenancy UX, dark
  theme, and mobile-first layouts are later work.
- Desktop-first polished SPA. The UI should feel like a GitHub-style operational
  tool: clear, restrained, dense enough for daily work, but not bare admin CRUD.
- All current roles and workflows are in scope: infra owner, infra consumer, and
  superuser/admin.
- User-facing domain terms stay aligned with the backend. API/domain `Block`
  and `Block Template` are shown with the same names in the UI.
- Other user-facing terms are Infra, Infra Scope, Provider Type, Provider,
  Data Source, Data File, and Job.

## Design Principles

- The central owner entity is Infra.
- The central consumer entry point is the Infra Scope list.
- Consumer flows must be maximally simple and straightforward. Editing a scope,
  calculating diff, and applying changes should be intuitive for an engineer
  without a guide.
- Owner and admin flows can be denser and more technical because setup,
  governance, and template maintenance are inherently more complex.
- Owners and consumers use the same screens. Permissions change which actions
  are enabled.
- Contextual roles are visible. A user can be an owner for one infra and a
  consumer for another scope.
- The app is not team-centric. A typical user has one team. If a user belongs to
  multiple teams, resources from all teams should be at hand, with team shown as
  metadata where needed.
- Tables use server pagination, filtering, and sorting. Default page size is 50.
- Destructive actions require confirmation; types with deletion impacts fetch a preview before delete.
- Entity editing happens inline on the detail screen after pressing a gear icon.
  Avoid separate edit screens unless the thing being edited is naturally an
  editor surface, such as a data file.
- Passwords and secret values use masked inputs. Once an input contains text, a hold-to-reveal eye button appears
  at its right edge and shows the entered text only while it is pressed. Saved secrets are never loaded back into
  inputs, so the button is absent until the user types a new value.

## App Shell

All authenticated pages share the same shell:

- Left sidebar with InfraBuffet branding and primary sections.
- Main content area with breadcrumb, title, contextual role badge, and primary
  actions.
- Top-right username menu with Profile and Logout.
- Bottom-left Settings entry for superusers.
- Detail pages use tabs for dense child data.
- No public pages except login. Unauthenticated users go to login.

Sidebar:

```text
Home

Consume
  Scopes

Provide
  Infras
  Data Sources

Audit
  Jobs
  Audit Log (superusers)

Admin
  Users
  Teams
```

The default post-login path is `/`. Home has Consume and Provide tabs for the
two primary user workflows. Consume is selected by default.

## Consumer Execution Path

Primary consumer flow:

1. Login.
2. Land on `/`.
3. Scan infra scopes available for action.
4. Open a scope.
5. Edit blocks if needed.
6. Click Diff & apply from the scope page.

The scope detail header keeps the Diff & apply action on State and Settings.
The Blocks tab owns the same action so it can use checked blocks as
scope; no selection means all blocks. Selected new Blocks also expose an
Import action: discover their Terraform resources, collect resource IDs,
run the import, review per-resource results grouped by Block, and optionally
continue into the normal Diff & apply flow for the same Blocks.

## Permissions and Role Display

The login response and `GET /api/users/me` include the current user,
`is_superuser`, and team links. The UI can infer common capabilities from
current user teams and entity links, then still handle API authorization errors
as the final source of truth.

Role badges:

- `Superuser`: user has global access.
- `Owner`: user belongs to the team that owns the infra.
- `Consumer`: user belongs to the team granted to the scope.
- `Read-only`: user can read the listed object but cannot act on it.

Scope rows must make read/write state obvious:

- Owner or consumer scopes show enabled block and Diff & apply actions.
- Read-only scopes show metadata, but block, Diff & apply, and
  mutation actions are disabled with a tooltip.
- Forbidden actions are shown disabled, not hidden, when the user can reasonably
  see the object.

API errors:

- `validation`: mark identified fields invalid and show their errors inline;
  reserve the global banner for form-level errors.
- `authentication`: redirect to login.
- `authorization`: keep the screen visible when data is already loaded, disable
  relevant actions, and show the API detail.
- `deletion_blocked`: show preventing entities from delete preview as links.
- `entity_locked`: show lock details from `extra`; no job link is assumed.

## Route Map

Frontend routes do not need to mirror API paths exactly, but they should stay
stable and implementation-ready.

| Route | Screen |
| --- | --- |
| `/login` | Login |
| `/` | Consume and Provide home |
| `/profile` | Current user profile |
| `/profile/changelog` | Current user changelog |
| `/settings/ldap` | Global LDAP authentication and team sync settings |
| `/scopes` | All visible scope list |
| `/scopes/:scopeId/blocks` | Scope blocks |
| `/scopes/:scopeId/state` | Scope state YAML/JSON |
| `/scopes/:scopeId/settings` | Scope metadata and grant settings |
| `/scopes/:scopeId/changelog` | Scope audit entries |
| `/infras` | Infra list |
| `/infras/new` | Create infra |
| `/infras/:infraId/overview` | Infra overview and setup checklist |
| `/infras/:infraId/scopes` | Infra scopes |
| `/infras/:infraId/block-templates` | Infra block templates |
| `/infras/:infraId/provider-types` | Infra provider types |
| `/infras/:infraId/providers` | Infra providers |
| `/infras/:infraId/provider-sync` | Infra provider sync source, rules, and runs |
| `/infras/:infraId/settings` | Infra settings |
| `/infras/:infraId/changelog` | Infra audit entries |
| `/block-templates/:id/changelog` | Block template audit entries |
| `/provider-types/:id/changelog` | Provider type audit entries |
| `/providers/:id/changelog` | Provider audit entries |
| `/block-templates/:blockTemplateId` | Block template detail |
| `/block-templates/:blockTemplateId/blocks` | Blocks using a block template |
| `/provider-types/:providerTypeId` | Provider type detail |
| `/provider-types/:providerTypeId/providers` | Providers using a provider type |
| `/providers/:providerId` | Provider detail |
| `/datasources` | Data source list across current user's teams |
| `/datasources/new` | Inline data source create form |
| `/datasources/:dataSourceId/files` | Data source files |
| `/datasources/:dataSourceId/settings` | Data source settings view and inline edit |
| `/datasources/:dataSourceId/changelog` | Data source audit entries |
| `/files/:fileId` | Data file editor |
| `/files/:fileId/changelog` | Data file audit entries |
| `/jobs` | Job audit list |
| `/jobs/:jobId` | Job detail with separate output and logs tabs |
| `/admin/teams/:teamId/changelog` | Team audit entries |
| `/audit` | Global audit log (superusers) |
| `/audit/:entryId` | Audit entry detail with change diff |
| `/admin/users` | User list |
| `/admin/users/:userId` | User detail |
| `/admin/teams` | Team list |
| `/admin/teams/:teamId` | Team detail and members |

## Common List Behavior

Every list screen uses the same table pattern:

- Search box mapped to API `q`.
- Column sorting mapped to API `sort` with Django-style values such as `name`
  and `-name`.
- Filters are defined by workflow need. If the current API lacks a required
  filter, add it to the API rather than weakening the UI.
- Pagination uses `page` and `size`; default `size=50`.
- Preserve table state in the URL query string. For example:
  `/scopes?page=2&size=50&sort=name&q=prod`.
- The column header row stays pinned to the top of the viewport (or of the scrolling area inside a dialog) while
  the rows scroll.

"Preserve" means browser back/forward, reload, and shared URLs keep the same
table view.

On a scope's Blocks tab, an advanced filter dialog edits search, template, name, status,
owner managed (Any/Yes/No), and block value criteria. An API-backed multi-choice dropdown selects templates using
`block_template__in` for one or more IDs.
The Name field has is and regex modifiers. Block Values has repeatable Field name and Field value rows.
Saved filters appear as tabs above the list, ordered by weight and name, with All and an ad-hoc Custom view.
The active saved tab shows a delete X and a settings icon for viewing or editing its filter; inactive tabs hide these
icons. The final + control creates a filter. Editing criteria or search from a saved tab creates a Custom view with a
save icon beside its tab. The selected view and ad-hoc criteria stay in the
URL. Sorting and page size remain separate table state.

## Common Detail Behavior

Detail pages use the same pattern:

- Header: entity name, ID, status/role badges, primary action buttons.
- Read mode by default.
- Gear icon enables inline editing for fields supported by `PATCH`.
- Save and Cancel appear only while editing.
- Delete button opens a confirmation modal first.
- Relation links navigate to related entity detail screens.
- Every detail view shows Created and Last updated near the header, using
  smaller text and lower visual weight than the title, status, and primary
  actions.

## Delete Preview Modal

Users, data files, saved filters, and API tokens show a confirmation with the already loaded target.
They call `DELETE` on confirm.
They do not fetch a delete preview. The backend checks permissions and validation on `DELETE`.

Other deletes use:

1. `GET .../:id/delete-preview`
2. Show target, `can_delete`, preventing entities, and cascade entities.
3. If `can_delete=false`, disable confirm and link preventing entities.
4. If `can_delete=true`, require explicit confirm and then call `DELETE`.

## Auth and Profile

### Login

Route: `/login`

API:

- `POST /api/login`
- `GET /api/users/me` for current user hydration after page refresh

Fields:

- Username
- Password

After success, store the returned user in frontend auth state and enter `/`.
On app load, call `GET /api/users/me`; if it returns authentication error,
redirect to login.

### Profile

Routes: `/profile` (Profile tab) and `/profile/changelog` (Changelog tab).

Purpose:

- Let users update their own email/password.
- Show username, email, superuser flag, and teams.
- Show the current user's audit entries through `GET /api/users/:id/auditentries`.

The Changelog tab uses the same user source and filters as the admin user changelog, including context filters and no
actor filter. It always shows the authenticated user's own entries.

Do not over-invest in profile UX for MVP.

## Scopes

### Consume and Provide Home

Route: `/`

API:

- `GET /api/scopes?mine=true`
- `GET /api/infras?mine=true`

Purpose:

- Provide direct entry points for consuming shared infrastructure and providing
  infrastructure to other teams.
- Keep search and pagination server-side with a fixed page size of 20.
- Preserve the selected tab, search, and page in the URL. Switching tabs clears
  search and pagination.

Consume columns:

- Infra / Scope, with separate links
- Granted to

Provide columns:

- Infra
- Owner team
- Type
- Scope count

Provide actions:

- Create Infra

### Scope List

Route: `/scopes`

API:

- `GET /api/scopes`

Purpose:

- Full scope index.
- Show all visible scopes, including read-only scopes.

Columns:

- Name
- Infra
- Role: Owner, Consumer, Read-only, Superuser
- Granted to
- Default provider

Filters:

- Search `q`
- `infra_id`
- `name`
- `mine`, checked by default; uncheck it to include every visible scope

Actions:

- Open scope
- Create scope, enabled for infra owners when an infra is selected or chosen
  in the create form

### Scope Detail

Default route: `/scopes/:scopeId/blocks`

API:

- `GET /api/scopes/:id`
- `GET /api/infras/:id/blocks?scope=:scopeId`
- `POST /api/scopes/:id/calcdiff`
- `POST /api/scopes/:id/applyplanned`

Tabs:

- Blocks
- State
- Settings

Header:

- Scope name
- Infra link
- Role badge
- Grant badge
- Default provider
- Diff & apply action on State and Settings tabs
  (omitted on Blocks, where the panel owns those actions)

Read-only scope behavior:

- Settings are read-only.
- Blocks tab is disabled if the API denies block list.

### Scope Blocks Tab

Purpose:

- List, select, create, edit, and delete blocks under a scope with as
  few steps as possible.

Columns:

- Selection checkbox
- Name
- Status: `new`, `applied`, `changed`
- Block Template
- Owner managed: Yes (blue badge) or No (neutral badge), matching other boolean table columns

Actions:

- Add Block
- Edit selected block through inline/detail panel or row expansion
- Delete selected block through delete preview
- Diff & apply selected blocks

Selection behavior:

- If no blocks are selected, diff means all blocks.
- If one or more blocks are selected, the diff request body uses
  `{"block_ids":[...]}`.
- Empty explicit selection should not send `[]`; treat no selection as omitted
  or `null` because `[]` means no blocks.

Block create/edit:

- Use generated form fields from the selected block template.
- Name is always editable unless locked by permissions.
- Values are generated from `form_fields`.
- Save relies on backend validation and then reloads the block/scope data.
- Secret fields show whether the saved value is defined without disclosing it.
- Owners and superusers can check Owner managed when creating a block; it defaults to off.
  The flag is visible and read-only afterward. Consumers can view owner-managed blocks; their Edit and Delete
  actions are disabled.

Generated field controls:

- `string`: text input, or select if `choices` exists.
- `number`: number input; it steps by whole numbers unless the field allows
  floating-point values.
- `boolean`: dropdown with True, False, and an unselected state so backend
  validation can report a missing required value.
- `provider`: searchable provider select scoped to the same infra and filtered
  by `provider_type`.
- `block`: searchable block select scoped to the same scope and
  filtered by `block_template`.
- `object`: a nested fieldset with generated controls for its scalar subfields.
- `array`: ordered repeatable items with add, remove, and move controls; object
  items use a nested fieldset.
- `internal`: omitted when creating a block. Existing blocks show internal values
  in a collapsed, read-only section below all configurable fields.
- `context`: no control and omitted from block forms, because InfraBuffet supplies
  its value to the module.

Object subfields and object array-item subfields support only `string`, `number`,
and `boolean` fields. They cannot be internal or secret. Object schemas cannot
contain further objects or arrays. Arrays can contain scalar items or objects
with scalar subfields. Values remain JSON objects and arrays in the existing
Block API payload; do not use a YAML editor for these generated fields. Optional
containers can be left unset or empty; required objects and arrays must contain
at least one property or item.

For block relation selects, first use available scope block
list data and client-filter by `block_template`. If this becomes slow, add
backend filtering later.

### Scope Diff and Apply Modal

Purpose:

- Calculate and show a job-backed diff, then schedule a verified apply of that
  exact job.

UI:

- Terminal-like diff viewer: black background, monospace font, framed window,
  three small Mac-style circles in the frame.
- Highlight `tf-plan` additions, removals, and changes using Terraform-style
  colors, including the add/change/destroy plan summary. Preserve the raw text
  and render missing or unsupported formats without highlighting.
- Spinner and label while diff/apply job is pending or running.

Actions:

- Cancel an active job
- Apply the displayed completed diff
- Close or start over

Behavior:

- Opening starts the scoped diff immediately and removes any older output.
- Applying requires typing `apply` exactly and sends the displayed diff job as
  `plan_job_id`.
- While applying, retain but visually mute the reviewed plan. On success retain
  it as the historical artifact, show `APPLIED`, and refresh scope/block data.
- Closing during active work warns that the job continues. Reopening resumes
  through the scope's `locked_by_job`; completed unapplied plans are discarded.
- Failed and cancelled jobs show status, a job-detail link, and a restart action.

### Scope State Tab

Purpose:

- Inspect `state` from scope detail.

UI:

- Read-only YAML/JSON viewer, monospace with line numbers. YAML is the default;
  users can switch to JSON.

### Scope Settings Tab

Editable by infra owners:

- Name
- Deduplicator
- Granted to team
- Default provider

Consumers and read-only users see disabled controls with tooltips.

## Infras

### Infra List

Route: `/infras`

API:

- `GET /api/infras`
- `POST /api/infras`

Purpose:

- Main owner entry point and central configuration index.

Columns:

- Name
- Team
- Type
- Executable
- Role

Filters:

- Search `q`
- `name`
- `type`, with Terraform and OpenTofu options
- `mine`, checked by default; uncheck it to include every visible infra

Create Infra:

- Use a normal create page, not a wizard, for MVP.
- After create, navigate to infra overview with a setup checklist.

Required create fields:

- Team
- Name
- Description
- Type: `terraform` or `opentofu`
- Executable, absolute POSIX path
- Dedup length, 1 to 5

The executable defaults to `/usr/bin/terraform` for Terraform and `/usr/bin/tofu` for OpenTofu. Changing the type
updates the executable only when it still contains the previous type's default; a custom path is preserved. Infra
settings do not offer a type editor, but the executable and other non-type fields remain editable.

### Infra Overview

Route: `/infras/:infraId/overview`

Purpose:

- Owner hub for an infra.
- Show next setup steps without forcing a wizard.

Setup checklist:

- Create provider type
- Create provider
- Create block template
- Create scope
- Calculate first diff

Each checklist item links to the relevant tab/screen.

### Infra Child Tabs

Infra detail uses primary tabs:

- Overview
- Scopes
- Block Templates
- Providers
- Settings
- Changelog (infra owner team and superusers)

Providers contains secondary tabs:

- Providers
- Provider Types
- Sync (infra owner team and superusers)

Routes:

- `/infras/:infraId/scopes`
- `/infras/:infraId/block-templates`
- `/infras/:infraId/provider-types`
- `/infras/:infraId/providers`
- `/infras/:infraId/provider-sync`
- `/infras/:infraId/settings`
- `/infras/:infraId/changelog`

Use the same list/detail patterns as top-level screens. Creation forms stay in
the tab context and navigate to the created entity or refresh the tab list.

Scopes tab:

- Shows all infra scopes under the current infra.
- Uses `GET /api/scopes?infra=:infraId`.
- Supports opening a scope, creating a scope, and seeing which team each
  scope is granted to.

## Block Templates

### Block Template List

Route: `/infras/:infraId/block-templates`

API:

- `GET /api/infras/:id/blocktemplates`
- `POST /api/infras/:id/blocktemplates`

Columns:

- Name
- IaC data source
- IaC path
- Validator
- Form field count

Creation note:

- Block templates require IaC and optional validator data sources.
- Data sources are owned by teams, not infra. If the needed data source does
  not exist, create it from the Data Sources section or from the block template
  data source picker.

### Block Template Detail

Route: `/block-templates/:blockTemplateId`

API:

- `GET /api/blocktemplates/:id`
- `PATCH /api/blocktemplates/:id`
- `GET /api/infras/:id/blocks?block_template=:blockTemplateId`

Tabs: Block Template, Blocks, and Changelog (see Infra Entity Changelogs).

The Block Template tab shows:

- Summary
- Form fields
- IaC module
- Validator

The Blocks tab (`/block-templates/:blockTemplateId/blocks`) lists blocks using this template with search, sorting,
and pagination in the URL. Edit and Delete actions appear only on the Block Template tab.

Visual form editing:

- Show each field as an ordered card with add, move up/down, and delete actions.
- Every field except `context` has a required machine name and mode, plus
  optional verbose name and description.
- Every field except `context` supports `required`, `optional`, and `internal`
  modes.
- `string` fields support an optional default, regular expression, or a list of
  choices. Regular expressions and choices are mutually exclusive.
- `number` fields support optional default, minimum, and maximum values, and an
  "Allow floating-point values" checkbox. Without it, only integers are accepted.
- `boolean` fields support an optional true/false default.
- `object` fields define a non-empty schema of string, number, and boolean
  subfields.
- `array` fields select string, number, boolean, or object items; object items
  define a non-empty schema of scalar subfields.
- `provider` fields select a provider type and optionally set a provider alias.
- `block` fields select another block template and require a block accessor.
- `context` fields have no type options. They are always `internal`, cannot have
  a verbose name or description, and a template can have at most one. Choosing
  the type sets the name to `ctx`; users can change it.
- Relation options use provider types and block templates from the same
  infra. A template cannot select itself as a block relation.
- Internal fields remain visible in this editor and read-only template details.
  Generated block forms omit them during creation and place them in a collapsed,
  read-only section when viewing or editing an existing block.
- Context fields remain visible in this editor and read-only template details,
  but are omitted from generated block forms.
- Object and array fields follow the generated-control behavior described in
  the Scope Blocks section above.

Supported field types:

- `string`
- `number`
- `boolean`
- `object`
- `array`
- `provider`
- `block`
- `context`

Supported field modes:

- `required`
- `optional`
- `internal`

IaC module:

- Data source select.
- Module directory path typeahead select.
- Path values are directories inferred from data files in the selected data
  source.
- User can type a prefix to narrow options.
- If the selected data source is local, show a plus button to create a new
  module directory in place, then select that directory.
- If the selected data source is git, the plus button is disabled with tooltip
  because directories come from synced files.

Validator:

- Optional.
- Type is `javascript` for current functional validation.
- Data source select.
- File path typeahead select with locked JavaScript preview below when a file
  is selected.
- For local data sources:
  - Show **Create file** when a data source is selected but no file is chosen.
    Clicking it opens an inline create panel with path input, editable code
    editor, and **Save file** / **Cancel** above the editor.
  - When a file is selected, hide **Create file** and show a locked preview with
    an **Edit** button. Clicking **Edit** unlocks the editor and shows **Save
    file** / **Cancel** above it.
  - Saving a validator file writes to the data source immediately via
    `validate_contents: js_validate`. Saving the block template is a separate
    step (show a short disclaimer).
  - Switching the selected file or data source discards unsaved inline edits.
- Git and REST data sources: file picker, sync helper text, and locked preview only.
- User context YAML/JSON editor below the validator file panel, YAML by default.
  Keep this section visually secondary to the validator file configuration.
- Full file editor page remains available from the preview link for advanced
  edits.

## Data Sources and Files

### Data Source List

Route: `/datasources`

API:

- `GET /api/datasources`
- `POST /api/datasources`

The sidebar links to `/datasources?mine=true`, and the list defaults to the
"Only my data sources" checkbox checked. Unchecking it sends `mine=false` and
shows all data sources readable by the user (including consumer-shared ones).
Picking a specific team in the team filter unchecks "Only my data sources" and
sends `team=<id>`; checking it again clears `team`. Results use one flat
server-paginated table. Ask for owning team on create.

Columns:

- Name
- Type
- Team
- File count
- Syncable
- Active sync job (`locked_by_job`)

Types:

- `local`
- `git`
- `rest`

Create and edit forms are inline forms on pages, not modals. Create lives at `/datasources/new` and follows the
infra create layout: a `PageHeader` with `Data Sources` / `Create` breadcrumbs and a single `Panel` form. The list
header **Create data source** link navigates there.

Create/edit fields (required labels show a red asterisk via `RequiredMark` with `aria-hidden="true"`, matching
other forms):

- Name
- Owning team (create only; read-only on settings)
- Type (selected on create, fixed and disabled after create)
- For local: no type values
- For git: URL, branch, username, password, include patterns
- For REST: base URL, parallel request limit, headers, and endpoints. Headers have a name, value, and secret flag.
  Endpoints have a relative path, output file path, optional JQ filter, and optional pagination query parameter,
  starting value, and increment. Secret header values stay masked; an untouched blank value preserves the saved
  secret on edit.

After create, navigate to the new data source's files page. Edit happens on `/datasources/:dataSourceId/settings`.

Git validation expectations:

- URL starts with `http://` or `https://`.
- Branch is required.
- Username is required if password is provided.
- Include patterns are an array of strings.

Actions:

- Open files
- Edit settings inline (owners only, disabled while a sync job is running)
- Delete through delete preview

### Data Source Files

Route: `/datasources/:dataSourceId/files`

API:

- `GET /api/datasources/:id/files`
- `POST /api/datasources/:id/files`

MVP layout:

- Flat table, not a tree.
- Columns: path, checksum.

Local data source:

- Create file enabled.
- Edit file enabled.
- Delete file requires confirmation without a preview request.

Git and REST data sources:

- File creation/edit/delete disabled with tooltip.
- Sync is the way files change. The detail header owns the violet sync action,
  and active job progress appears as a separate content row.

### Data Source Settings

Route: `/datasources/:dataSourceId/settings`

API:

- `GET /api/datasources/:id`
- `PATCH /api/datasources/:id`

- Displays the current settings in read mode by default in a single `Data source settings` panel: owning team,
  name, fixed type, and Git or REST connection settings. Secret values stay masked and are never loaded into
  inputs. REST Add/Remove header and endpoint buttons appear only while editing.
- The panel header **Edit** button enables fields inline for owners and shows **Cancel** and **Save settings** at
  the bottom of the form. Users outside the owning team see disabled fields and a disabled **Edit** button with
  the owner-only tooltip. **Edit** is also disabled while a sync job is running.
- **Save settings** sends only changed fields (`name` and/or `type_values`) to `PATCH /api/datasources/:id`. When
  nothing changed, it exits edit mode without a request because the API rejects no-op updates. On success, detail
  and list queries are invalidated, edit mode closes, and `Settings saved.` is shown.
- **Cancel** discards unsaved edits and returns to read mode.
- The list row edit action and the files header **Edit** button navigate to this route directly in edit mode.
  Opening it from the Settings tab shows read mode first.

### Data File Editor

Route: `/files/:fileId`

API:

- `GET /api/files/:id`
- `PATCH /api/files/:id`

UI:

- Path field.
- For files the user cannot edit (REST and Git files, and local files for non-editors):
  - When contents parse as a JSON object or array (detected from content, independent of file name or source type),
    show a formatted viewer with a `JSON` / `YAML` toggle, `JSON` selected by default, 2-space indented JSON,
    syntax highlighting, line numbers, and code folding. YAML is converted when selected.
  - Otherwise show the existing read-only text editor; JavaScript syntax highlighting when opened as validator code
    (`?language=javascript` or `.js` path takes precedence over JSON formatting).
  - Viewing never changes the stored file contents.
- For editable local files, keep the text editor for path and contents editing unchanged.
- Save writes `path` and/or `data`.

Keep the editor simple. No full IDE behavior in MVP.

## Provider Types and Providers

### Provider Types

Route: `/infras/:infraId/provider-types`

API:

- `GET /api/infras/:id/providertypes`
- `POST /api/infras/:id/providertypes`
- `POST /api/providertypes/:id/schemasync`

Columns:

- Name
- Link
- Version
- Providers (`provider_count`). Positive counts link to the providers tab filtered by that provider type.
  Zero appears as plain text.
- Schema sync state
- Actions. The plug-and-plus icon opens the **Create provider** form with the row's type selected for infra owners.

Create fields:

- Name
- Link
- Version
- Secret overrides, one JSON Pointer per line, with a hint explaining secret treatment and `*` traversal

Editable fields:

- Version
- Secret overrides
- Default values as a schema-driven form, available after a usable schema has synced

Version and secret overrides remain editable when the schema is unavailable. Saving only defaults does not start
schema synchronization. Default secrets are blank on edit. Blank input preserves a defined secret, new input replaces
it, and explicit clear removes it.

Detail routes:

- `/provider-types/:providerTypeId`
- `/provider-types/:providerTypeId/providers`

The Providers tab sits before Changelog and shows `provider_count` in a badge. It uses the infra providers table,
fixed to the current provider type, with search, sorting, and pagination but no provider-type filter control. Its
**Create Provider** action uses the standard provider creation form with the current provider type preselected.

Selecting **Edit** opens the edit form in place of the detail cards. Saving or canceling returns to the detail view.
Provider and provider type edits can be saved from the page header or the bottom of the form.

Detail sections:

- Summary
- Read-only default values, with empty and schema-unavailable states
- Schema inspector
- Active job link and cancellation while schema sync is running

The default-values panel shows only configured defaults. Configured secrets appear as **Defined**.

Schema inspector:

- Show provider schema as expandable YAML/JSON or structured tree, YAML by
  default.
- Show a badge and spinner while `locked_by_job` is present.
- Allow schema sync action when permitted.
- Disable editing and manual schema sync while `locked_by_job` is present.

### Providers

Route: `/infras/:infraId/providers`

API:

- `GET /api/infras/:id/providers`
- `POST /api/infras/:id/providers`

When the unfiltered Providers list and the Provider Types list are both empty, a reusable **Prerequisites** state
replaces the ordinary empty state. It explains that a provider type is required and links **Create Provider Type** to
`/infras/:infraId/provider-types?create=true`, which opens the creation form. The action is disabled outside the
infra owner team.

Columns:

- Name
- Provider Type
- Managed by: a **Sync** badge for providers managed by provider sync, otherwise Manual

Create/edit fields:

- Name
- Provider type select
- Effective values as a form generated from the selected provider type's `schema.provider`:
  - top-level strings, numbers and booleans use native controls;
  - top-level objects, arrays, maps and untyped values use individual YAML editors;
  - each YAML field provides a help dialog showing that field's JSON Schema as YAML;
  - saving is disabled until the selected provider type has a usable synced schema.
- Inherited values have a **Provider type** origin badge. Ordinary local values have no origin decoration. Editing an
  inherited value creates a local override; clearing a non-secret override removes the key and restores the default.
  Create and edit submit only explicit overrides, never inherited presentation values.
- Required values inherited from the provider type can be submitted without a local override. Schema validation errors
  remain backend-authoritative.
- Provider attributes marked as secrets by the synced schema are omitted from read responses. Local and inherited
  secrets show only Defined with their origin; absent secrets show Not set. Secret controls are empty on edit, explain
  that new input overwrites and blank input preserves when a value is defined, and allow optional secrets to be
  explicitly cleared. A local secret override can instead use the provider-type default, including for required
  secrets, without exposing the default.
- Blank or whitespace-only complex YAML deletes the local key. Explicit YAML `null`, `{}`, and `[]` remain intentional
  values. Blank complex secret input preserves the secret rather than clearing it.
- If an inherited YAML value contains a nested secret, warn that a local override replaces the entire value. Once
  overridden, the form stops counting the inherited secrets as defined.

The provider detail values panel uses the same schema-based layout in read-only mode and shows one effective
configuration. It identifies inherited origins and shows whether each visible secret, or any nested secret, is defined
without disclosing its value.

The provider detail summary shows whether provider sync manages the provider. Infra owners switch management with a
**Manage by provider sync** checkbox in the edit form. It is checked for managed providers and unchecked for manual
providers. Brief help text links to the provider sync rules. The checkbox is disabled until the provider type has a
sync rule. Saving applies sync
management changes together with any value changes.

### Provider Sync

Route: `/infras/:infraId/provider-sync`

API:

- `GET /api/infras/:id/providersync`
- `PATCH /api/infras/:id/providersync`
- `POST /api/infras/:id/providersync`

The tab is disabled for users outside the infra owner team, and the route shows a restriction notice. Superusers have
access.

Inventory source panel:

- Shows the configured data source and the number of enabled rules.
- Edit selects a data source of the infra owner team or clears it. Clearing fails while rules remain.

Rules panel:

- Lists every provider type of the infra with its rule state (Enabled, Disabled, or Not configured), inventory file,
  name path, and number of bound fields.
- Row actions configure or edit the rule, sync only that type, and remove the rule after a confirmation that its
  providers stop being managed by sync. Configuring is disabled until an inventory source is set, and syncing a type
  needs an enabled rule.
- The rule editor opens under its row. Fields: Enabled, inventory file, name path, and repeatable field bindings of a
  provider field and a record JSON Pointer. The inventory file uses the searchable data-file picker of the validator
  file section, over the inventory source. Editing a rule preselects its saved file; if the source no longer has it, a
  notice says so and saving without another pick keeps the saved path. Provider fields come from the
  synced schema and mark required properties; without a schema they are free text and a notice explains that enabled
  rules need one. A new rule starts with bindings for required properties that have no provider-type default. A hint
  lists required properties still lacking a binding or default.
- Saving sends every rule, because `rules` replaces the full list. Validation errors appear beside the rule's file,
  name path, and binding inputs.

The header **Sync providers** action starts a job for all enabled rules. It is disabled without a source or an enabled
rule. Editing and syncing are disabled while a provider sync job runs; active job progress and cancellation appear as a
separate content row. When the job ends, a results panel lists per provider type the created, updated, unchanged, and
deleted counts, its error, skipped name conflicts linked to the matching providers, and retained providers with links
to the scopes or blocks that still use them.

## Jobs

### Job List

Route: `/jobs`

API:

- `GET /api/jobs`

Purpose:

- Audit-oriented global job history.

Columns:

- ID
- Workflow
- Status
- Started
- Finished

Filters:

- Search `q` over workflow
- `workflow`
- `status`

Sort:

- `id`, `-id`
- `workflow`, `-workflow`
- `status`, `-status`
- `started_at`, `-started_at`
- `finished_at`, `-finished_at`
- `created_at`, `-created_at`

Statuses:

- `pending`
- `running`
- `completed`
- `failed`
- `cancelled`

Workflows:

- `datasource_sync`
- `provider_type_schema_sync`
- `provider_sync`
- `calc_diff`
- `apply`

### Job Detail

Route: `/jobs/:jobId`

API:

- `GET /api/jobs/:id`
- `POST /api/jobs/:id/cancel`

Sections:

- Summary
- Arguments YAML/JSON
- Output YAML/JSON when present
- Logs

Logs:

- Monospace timeline.
- Levels: `info`, `warning`, `error`.
- Show `extra` as collapsible YAML/JSON, YAML by default.

## Audit Log

### Audit Entry List

Route: `/audit`

API: `GET /api/auditentries`

- Superusers only. The sidebar hides the item for other users and the page shows a restriction notice.
- Columns: a narrow row expander, ID (links to the detail), Time, Action badge, Object (type and link),
  Context (type and link), Actor, and Job (workflow and link) for workflow entries.
- Rows are collapsed by default. The expander shows a right chevron when collapsed and a down chevron when expanded;
  its accessible name and expanded state identify the entry, and it controls the following full-width detail row.
- Create, update, and delete details use the same diff hunks as the full entry page. Execute details show the job
  arguments in a read-only YAML/JSON editor. Individual expansion uses the entry detail endpoint, with row-local
  loading and retryable errors. Forbidden details show a permission message without requesting the entry endpoint.
- "Expand all" captures the rendered entry IDs and makes one request to the same source with
  `detail=true`, `page=1`, the captured ID count as `size`, and one repeated `id` parameter per captured entry. It does
  not copy search, filters, dates, or sort. Responses are matched by entry ID, not order, so newly created entries or
  list reordering cannot change the batch. Batch loading and errors appear at the controls, and retry uses the same IDs.
- "Collapse all" only hides rows. Expansion and current-page batch state are local, never URL-backed, and reset when
  the source, page, page size, search, filters, or sort changes. Cached details survive collapse and re-expansion.
- These controls and inline details apply to every shared audit list, including lists without search and filter
  toolbars. Existing ID links and full-detail navigation remain available.
- Sort by `id`, `created_at`, or `action`; the default is `-created_at`.
- Search maps to `q`. The Filters modal edits search, actions, object types and workflows (multi-select
  dropdowns), actors, job IDs, a created-after/created-before range, and the context team, infra, or scope. The
  Filters button shows the number of active filter parameters.
- Applied search and filters show as chips under the search bar, one per filter with all its values (actor and
  context filters show names). The chip's X removes that filter and "Clear all" (shown for two or more chips)
  removes all of them, including the search, without opening the modal. Both reset the page.
- Date fields use the shared English calendar rather than native date inputs, which follow the browser
  language. They take local `YYYY-MM-DD HH:mm` in 24-hour time; a date alone means 00:00 for "after" and
  23:59 for "before".
- Filters use the API parameter names in the URL, repeated for multiple values (`?action=create&action=delete`).
  Search, filters, sorting, page, and size are URL-backed; lists default to 50 rows.
- The list panel takes a source (global, scope, or team) so scope and team audit views reuse it. Context
  filters apply only to the global source.

### Scope Changelog

Route: `/scopes/:scopeId/changelog`, the Changelog tab of a scope.

API: `GET /api/scopes/:id/auditentries`

- Uses the audit list panel with the scope source. The tab is disabled for roles that cannot read the
  scope's Blocks, matching the API's block-list permissions.
- The list holds block changes and the scope's planned-apply and import runs. Context is always the scope,
  so the Context column and context filters are hidden. The object type filter is hidden because the action
  filter already separates block changes from `execute` runs. Workflows offer only `apply_planned` and
  `do_import`.
- Opening an entry keeps the changelog, with its filters, as the detail page's breadcrumb parent.

### Infra Entity Changelogs

Block template, provider type, and provider detail pages have tabs for the entity (named after it, for example
"Provider") and Changelog. Block templates also have a Blocks tab between them. Provider types have a Providers tab
with a related-provider count badge in the same position.

Routes: `/block-templates/:id/changelog`, `/provider-types/:id/changelog`, `/providers/:id/changelog`.

API: `GET /api/teams/:teamId/auditentries?object=<entity_type>:<id>`, where the team is the infra's owner team and
the entity type is `block_template`, `provider_type`, or `provider`.

- Uses the audit list panel with the object source, like the block changelog: Object and context are always the
  entity and its infra, so those columns are hidden, and there is no search or filters. The list only sorts and
  pages, with sorting and paging in the URL.
- Provider type lists also hold `execute` entries of manual schema syncs, so they show the Job column.
- The tab is disabled for users outside the infra owner team, and the route shows a restriction notice; superusers
  have access. Opening an entry keeps the changelog as the detail page's breadcrumb parent.

### Data Source Changelog

Local data source pages have two tabs: Files and Changelog. Git and REST data source pages have three tabs:
Files, Settings, and Changelog.

Route: `/datasources/:dataSourceId/changelog`.

API: `GET /api/teams/:teamId/auditentries?context_datasource=:dataSourceId`, where the team is the data source's
owning team.

- Uses the audit list panel with the data source source. The list holds the data source's own changes, its manual
  data file changes, and its sync runs.
- Context is always the data source, so the Context column and context filters are hidden. Object types offer
  `data_source` and `data_file`. The workflow filter is hidden because the `execute` action already selects sync
  runs; the Job column and job filter stay.
- The tab is disabled for users outside the owning team, and the route shows a restriction notice; superusers have
  access. Opening an entry keeps the changelog, with its filters, as the detail page's breadcrumb parent.

### Data File Changelog

Data file pages of local data sources have two tabs: File and Changelog. Git and REST file pages have no tabs,
because synchronized files change only through syncs, which the data source changelog records; their changelog
route shows a notice.

Route: `/files/:fileId/changelog`.

API: `GET /api/teams/:teamId/auditentries?object=data_file:<id>`, where the team is the data source's owning team.

- Uses the audit list panel with the object source, like infra entity changelogs: Object and context are fixed, so
  those columns are hidden, and there is no search or filters. The list only sorts and pages.
- Access matches the data source changelog.

### Infra Changelog

Route: `/infras/:infraId/changelog`, the Changelog tab of an infra.

API: `GET /api/teams/:teamId/auditentries?context_infra=:infraId`, where the team is the infra's owner team.

- Uses the audit list panel with the infra source. The tab is disabled for users outside the owner team, and the
  route shows a restriction notice, matching the team route's permission. Superusers have access.
- The list holds entries whose context is the infra or belongs to it: the infra, its scopes, blocks, block
  templates, providers, and provider types, plus planned-apply, import, provider type schema sync, and provider sync
  runs.
- All columns stay: the Context column tells infra-level entries from scope-level ones. Object types offer those
  entities only, and workflows offer `apply_planned`, `do_import`, `provider_type_schema_sync`, and
  `provider_sync`. The context filters are hidden because the route fixes the context infra.
- Opening an entry keeps the changelog, with its filters, as the detail page's breadcrumb parent.

### Block Changelog

The block detail dialog has Block, Outputs, and Changelog tabs; the dialog for a new block has no tabs.

The Outputs tab shows the block's read-only `outputs` in a YAML/JSON viewer. A block with no outputs shows an empty
state saying that outputs appear after a successful apply.

API: `GET /api/scopes/:id/auditentries?object=block:<id>`

- Columns: row expander, ID, Time, Action, and Actor. Object, context, and job are always the same block, its scope,
  and none, so those columns are hidden. Inline and current-page expansion work as in the shared audit list.
- There is no search or filters; the list only sorts and pages. Sorting and paging stay in the dialog's
  local state, so they never change the page URL and survive switching tabs while the dialog is open. Pages
  hold 25 entries, with no page-size control. Changing sort or page collapses expanded rows.
- The dialog caps the list's height. Only the rows scroll, under a sticky column header; pagination stays in
  view. An opened entry likewise keeps its "Back to changelog" bar in view.
- Selecting an entry ID shows its diff inside the tab with a "Back to changelog" button that returns to the
  same list view. The user never leaves the dialog.
- The Block tab's form stays mounted while the Outputs or Changelog tab is shown, so unsaved edits are kept.

### Audit Entry Detail

Route: `/audit/:entryId`

API: `GET /api/auditentries/:id`

- Readable by any user the API allows; errors such as 403 and 404 show the API error banner.
- The breadcrumb returns to the list the entry was opened from, or to the Audit Log otherwise.
- The title summarizes the action and object, for example "Updated block web".
- Summary: time, action, actor, object, context, and job.
- `execute` entries show the job arguments as read-only YAML/JSON.
- Other entries show changes as GitHub-style hunks, one per change. The header is the path below the changed
  entity, such as `values/region`. Removed lines are red with `-`, added lines are green with `+`. Values are
  pretty-printed JSON with sorted keys.
  - Object and array replaces show a line diff. Unchanged runs more than three lines from a change collapse
    behind a "Show N unchanged lines" toggle.
  - Create and delete entries show the full snapshot as a single all-added or all-removed hunk.
  - Entities removed with a delete appear under "Also deleted".
  - Secret changes list the path with "value changed (hidden)"; secret values are never shown.

## API Tokens

Routes: `/api-tokens` for personal tokens and `/admin/api-tokens` for superuser administration.

- The user menu links to personal API tokens. Personal requests always use `mine=true`, including for superusers.
- Superusers see API Tokens in the Admin sidebar and can manage all tokens or create one for another user.
- Tables show name first, then permissions, creation time, expiry, and deletion actions.
  Administration also shows the user.
- Permissions show one badge per granted permission (Write, Workflows, and Apply, which is highlighted as a
  warning), or a neutral Read only badge when the token has none.
- Name search sits above the table. The filters modal provides exact name, Write, Workflows, and Apply
  (each All/Yes/No), and an admin-only user picker.
- Search, filters, sorting, and pagination are URL-backed. Lists default to 50 rows, newest first.
- Clicking a token name opens read-only metadata. Existing token values are never displayed.
- Creation asks for name, a Permissions group, and an editable expiration date with an English popup calendar.
  The group explains that tokens can always read what their user can read and can never create API tokens or
  change passwords. It has Write, Workflows, and Apply checkboxes, each with a one-line description and unchecked
  by default. Token details show the permission badges.
  Expiration defaults to Never expires; the popup includes that option.
  Tokens remain valid through the selected local date.
  Administration also asks for a user, defaulting to the current user. Name and user are marked as required.
- The newly created credential is shown once with a Copy button. Save it before closing the dialog.
- Deletion uses confirmation only, never a delete-preview request. Deleting immediately revokes the token.
- Browser authentication continues to use session cookies.

## Admin

### Users

Route: `/admin/users`

API:

- `GET /api/users`
- `POST /api/users`

List columns:

- Username
- Email
- Superuser
- Teams

Superuser actions:

- Create user
- Update email/password/superuser flag
- Delete through delete preview

Normal authenticated users can read users as API allows. Disabled controls use
tooltips.

### User Detail

Routes: `/admin/users/:userId` (User tab) and `/admin/users/:userId/changelog` (Changelog tab).

API:

- `GET /api/users/:id`
- `GET /api/users/:id/auditentries` (Changelog tab)

Sections:

- Profile fields
- Teams
- Deletion

Team membership can be managed here by adding/removing the user from teams.
The Changelog tab uses the audit list panel with the user source and includes context filters, but no actor filter.
It is available to the user themself and superusers. For other users, the tab is disabled and the route shows a
restriction notice without requesting audit entries. The notice names the signed-in user and the owner, because MCP
results link to the API token owner's changelog, which may be opened from a browser signed in as someone else.

### Teams

Route: `/admin/teams`

API:

- `GET /api/teams`
- `POST /api/teams`

List columns:

- Short name
- Full name

### Team Detail

Routes: `/admin/teams/:teamId` (Team tab) and `/admin/teams/:teamId/changelog` (Changelog tab).

API:

- `GET /api/teams/:id`
- `GET /api/teams/:id/members`
- `POST /api/teams/:id/members`
- `DELETE /api/teams/:id/members`
- `GET /api/teams/:id/auditentries` (Changelog tab)

Sections:

- Team fields
- Members
- Data sources link/list summary
- Deletion

Membership is manageable from both team detail and user detail.
Team create, update, delete, and membership writes are superuser-only.
Team short names are submitted as entered; validation is handled by the backend.
Team creation and editing highlight invalid fields and show API field errors beneath their controls.
Team creation and editing include an "Allow creating infra" checkbox, unchecked by default for new teams.
Team details show its current value. Superusers can create infra regardless of this flag.

The Changelog tab uses the audit list panel with the team source: every entry whose context is the team or belongs
to it (its infras, scopes, blocks, data sources, and so on). All columns, object types, and workflows stay; the
context filters are hidden because the route fixes the team. The tab is disabled for users outside the team, and
the route shows a restriction notice; superusers have access. Opening an entry keeps the changelog, with its
filters, as the detail page's breadcrumb parent.

## Visual System

Direction:

- Light theme only.
- GitHub-inspired colors, controls, spacing, and table treatment.
- Polished operational interface, not a marketing site.
- Use restrained neutral surfaces, clear borders, and status colors.

Layout:

- Left sidebar fixed width.
- Page content max width only where readability matters; tables use available
  width.
- Detail pages use tabs and two-column metadata where useful.
- Cards are for repeated items or contained panels only; do not nest cards.

Controls:

- Gear icon for edit mode.
- Trash icon for delete.
- Play/refresh-like icons for sync, diff, apply where appropriate.
- Disabled controls always have tooltips.
- Statuses use badges with consistent colors.

Status colors:

- Success/completed/applied: green
- Pending/running/syncing: blue
- Changed/warning: yellow
- Failed/error/deletion blocked: red
- New/neutral/read-only: gray

## Component Inventory

A component inventory is the list of reusable UI pieces the frontend should
build once and use across screens.

Core components:

- App shell
- Sidebar navigation
- Breadcrumbs
- Page header
- Role badge
- Status badge
- Server table
- Filter bar
- Pagination controls
- Delete preview modal
- Error banner
- Inline field errors
- Tooltip
- Inline edit section
- Relation link
- YAML/JSON editor
- Code editor
- Terminal diff viewer
- Job status poller
- Data source path picker
- Create-local-file modal
- API-backed entity picker (single-field search, ten-item pages, infinite scroll)
- Empty state

Domain components:

- Scope role badge
- Block status badge
- Block generated form
- Nested object and repeatable array field controls
- Block selection toolbar
- Infra setup checklist
- Provider schema inspector
- Job log timeline
- Team member picker

## API Notes for Frontend

Current relevant API defaults and conventions:

- Base path: `/api`
- Current user: `GET /api/users/me`
- Pagination: `page`, `size`, default size 50
- Search: `q`
- Sort: Django-style field names, for example `name` and `-name`
- Lists return `{items,total,last_page}`
- Foreign-entity pickers request `size=10`, search with `q`, and append the
  next page until `last_page=true`. Bounded session relationships may use
  static options.
- Relation reads use `{id,name}` links
- Relation writes use IDs
- Delete preview exists for all deletable entities
- Delete confirmation names the target type and asks for impact review only when dependencies or cascades are present.
- Long-running operations return a Job; poll `/api/jobs/:id`

Current API constraints to respect:

- Data file create/update/delete only works for local data sources.
- Git data sources change via sync.
- Scope update/delete and block create/update/delete are blocked while
  scope apply/diff lock is active.
- Scope calc diff accepts omitted or null `block_ids` for all blocks.
- Scope planned apply accepts only a completed diff job ID.
- Empty `block_ids: []` means no blocks and should not be used for
  ordinary "nothing selected" state.

## Open Questions and API Gaps

- There is no explicit capabilities endpoint. The UI should infer obvious roles
  from user teams and entity links, but API authorization remains final.
- Block relation selects may need better backend filtering for large
  scopes. Current MVP can fetch scope blocks and client-filter by
  block template.
- Data file path typeahead can start with `q`; if prefix matching is required
  exactly, backend filtering can be tightened later.

## Later Boundary

Do not include in MVP:

- Dark theme
- Mobile-first layouts
- Secrets management
- Approval mode / owner-only apply mode
- Branching support
- Rich dashboard analytics
- Full IDE-style file editor
- Separate edit pages for ordinary entities
