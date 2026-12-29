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

Use a REST data source to store JSON responses as `.json` files. It's especially useful for:

* Providers synchronization with an external source.
* Functional validation based on data fetched from external systems.

Configure these settings:

| Setting | Meaning |
| --- | --- |
| Base URL | Absolute HTTP or HTTPS URL shared by every endpoint. |
| Headers | Optional headers sent with every request. Header names must be unique regardless of capitalization. |
| Parallel requests | Maximum number of endpoints fetched at once; defaults to 5. |
| Endpoints | The remote paths to fetch and the local files in which to store their responses. |

Mark a header as secret when it contains a token or other credential. Secret values stay hidden in the source details
and change history. InfraBuffet sends `Accept: application/json` unless you configure a different `Accept` header.

Configure each endpoint with:

| Setting | Meaning |
| --- | --- |
| Path | Path relative to the base URL, including any fixed query parameters. |
| File path | Unique path of the JSON file to create in the data source. |
| jq filter | Optional [JQ](https://jqlang.org/) expression that selects or transforms the response. |
| Pagination | Optional query parameter, starting value, and increment used to fetch successive pages. |

For example, use `https://netbox.example.com` as the base URL and add an endpoint with path
`/api/dcim/devices/?limit=100`, file path `netbox/devices.json`, and jq filter `.results`. The resulting file contains
the device list rather than the complete response object.

Every response must contain one JSON value, and the jq filter must produce exactly one result. For a paginated
endpoint, each filtered page must be an array. InfraBuffet combines the arrays and stops at the first empty page.
The starting value must be 0 or 1, and the increment must be positive. The pagination parameter replaces a parameter
with the same name in the endpoint path; fixed parameters such as `limit=100` remain in place.

Run **Sync** and wait for its job to finish. A successful synchronization creates or updates one read-only file per
endpoint and removes files belonging to deleted endpoints. A failed fetch or transformation leaves the previously
stored files unchanged.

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
