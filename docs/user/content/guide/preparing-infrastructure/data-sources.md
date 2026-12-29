---
title: "Data sources"
weight: 2
---

# Data sources and files

A data source stores the module and validator files used by block templates. It belongs to a team. Templates can use
module and validator files from different data sources, but they must belong to the infrastructure's owning team.

The three source types are **Local**, whose files you edit in InfraBuffet, **Git**, whose files are imported from a
repository, and **REST**, whose JSON files are fetched from HTTP endpoints. Jobs use the stored files; a Git commit or
REST API change does not affect a job until the source is synchronized.

## Create a data source

Choose the owning team and give the source a name such as `platform-modules`. The name starts with a letter or digit,
contains only letters, digits, `.`, `_`, or `-`, and must currently contain at least two characters, up to 255.
The type cannot be changed after creation.

### Local

Create files with relative paths such as `modules/network/main.tf` or `validators/network.js`. Paths must remain
inside the source; absolute paths and `../` escapes are rejected. File paths are normalized and limited to 255
characters. You can create, edit, and delete local files.

### Git

Configure an HTTP or HTTPS repository URL, a branch, optional username/password credentials, and include patterns.
SSH URLs are not supported. A repository access token can occupy the password field when the Git server accepts that
authentication method.

Include patterns match repository-relative paths. For example:

```text
**/*.tf
validators/*.js
```

Patterns are alternatives: a file is included if any pattern matches. **An empty pattern list imports no files.**
Include every file a module requires, such as templates or scripts, as well as its Terraform files. An invalid pattern
will not match files.

Run **Sync** and wait for its job to finish. Synchronization creates or updates included files and removes stored files
that disappeared or no longer match. Inspect the imported file list before configuring a template. Git files are
read-only in InfraBuffet; edit them in Git and synchronize again.

### REST

A REST source issues GET requests to multiple endpoints on one absolute HTTP or HTTPS `base_url`. Each endpoint has a
relative `path` and a local `file` path. File paths are normalized and must be unique and stay inside the source.
Headers are shared by every endpoint; `Accept: application/json` is added when no `Accept` header is configured.
Endpoints are fetched concurrently, up to `max_parallel` at a time. This setting defaults to 5 and must be at least 1.
Pages within each endpoint are still fetched sequentially.

```json
{
  "base_url": "https://netbox.example.com",
  "max_parallel": 5,
  "headers": [
    {"name": "Authorization", "value": "Token secret", "secret": true},
    {"name": "Accept", "value": "application/json"}
  ],
  "endpoints": [
    {
      "path": "/api/dcim/devices/?limit=100",
      "file": "netbox/devices.json",
      "jq": ".results",
      "pagination": {"query_param": "offset", "start_from": 0, "increment_by": 100}
    },
    {
      "path": "/api/dcim/sites/",
      "file": "netbox/sites.json",
      "jq": ".results"
    }
  ]
}
```

Header names must be unique case-insensitively. Set `secret` independently on each header; it defaults to `false`.
Secret values are omitted from data-source GET responses and audit snapshots. When sending a redacted configuration
back in a PATCH, an existing secret header can omit `value` to retain its stored value. A new secret header and every
non-secret header must include `value`. An explicitly empty string replaces the stored value with an empty string.
Omitting `headers` preserves the complete list; supplying it replaces the complete list.

Every response must contain exactly one JSON value. An optional `jq` expression transforms that value and must produce
exactly one result. Without pagination, the resulting value can have any JSON type and is stored as compact JSON.
With pagination, every filtered page must be an array. The source stores the concatenation of all non-empty pages and
stops at the first empty array. `start_from` must be 0 or 1, and `increment_by` must be positive. The dynamic
`query_param` replaces a parameter with the same name in the endpoint path; static parameters such as `limit=100`
remain in place. An endpoint may fetch at most 1000 pages, and a non-empty 1000th page fails the sync.

Run **Sync** to create or update one read-only file per endpoint. Supplying `endpoints` in a PATCH replaces the whole
list; omitting it preserves the list. Removed endpoints have their stored files deleted on the next successful sync,
and an empty endpoint list removes all files belonging to the REST source. A failed fetch or transformation leaves
the previously stored files unchanged.

## Organize module paths

A layout can contain several modules and separate validators:

```text
modules/network/main.tf
modules/network/variables.tf
modules/server/main.tf
validators/network.js
```

Set a template's module path to `modules/network`; use `.` when the module occupies the source root. The module path
is a directory, not the path of an individual `.tf` file

Editing or synchronizing shared files changes what future jobs use. Review affected scopes with a fresh diff.
Source and file deletion previews show references that prevent removal; update the referencing templates first.
