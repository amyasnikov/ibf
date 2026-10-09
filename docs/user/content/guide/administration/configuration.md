---
title: "Configuration reference"
weight: 2
---

# Configuration reference

Process configuration comes from CLI flags and explicitly bound environment variables. LDAP configuration is stored
in PostgreSQL and managed through application settings. There is no CLI configuration-file loader or automatic
`.env` loading in the application.

## Process settings

| Setting | Applies to | Default / behavior |
| --- | --- | --- |
| `--dburl`, `IBF_DBURL` | All database commands | Required PostgreSQL URL; explicit flag takes precedence. |
| `--bind` | `run`, `runweb` | `127.0.0.1:8009`. |
| `--maxparallel` | `run`, `runworker` | 100 concurrent jobs per worker process; must be positive. |
| `--no-migrate` | `run` | False; enable to skip startup migrations. |
| `IBF_CORS_ORIGINS` | `run`, `runweb` | Comma-separated allowed browser origins; unset installs no CORS middleware. |
| `IBF_DEBUG` | Web server | Boolean enabling Gin debug mode; not an authentication bypass. |
| `TMPDIR` | Temporary file operations | Go's temporary directory selection when set. |

For example:

```sh
export IBF_CORS_ORIGINS='https://portal.example.com,https://tools.example.com'
./dist/infrabuf runweb --bind 0.0.0.0:8009
```

These origins are browser origins, not URL path prefixes. Same-origin UI/API deployment normally needs no CORS setting.
Database credentials belong in your deployment's secret handling, not a committed command or `.env` file.

## Command roles

- `run`: apply pending migrations unless disabled, then start web and worker together.
- `runweb`: start the HTTP server only.
- `runworker`: consume queued jobs only.
- `migrate`: run Goose migration commands such as `status` and `up`.
- `addsuperuser`: create a local superuser with `--username`, `--password`, and optional `--email`.

Use `infrabuf <command> --help` for the command's accepted flags. There are no CLI flags for database pool sizing,
per-workflow concurrency, validator timeouts, or session lifetime in the current implementation.

## Terraform execution

An infrastructure stores its own executable path, provider versions, and block-name deduplication settings.
Those are application records, not global CLI flags. Every worker needs the selected executable and access to the
services its providers manage.

The default Terraform adapter forwards `HOME`, `PATH`, and `TMPDIR` when present and supplies an Infrabuf-managed
`TF_PLUGIN_CACHE_DIR` under the temporary directory. It does not forward arbitrary `AWS_*`, `TF_VAR_*`, proxy, or
other worker environment variables. Setting those on the worker alone does not make them available to Terraform.
Use supported provider configuration/authentication and verify it in a test plan.

## Stored application settings

Superusers manage LDAP under **Settings** or `GET/PATCH /api/v1/settings`. PATCH recursively merges supplied settings;
omitted properties retain their stored values. The resulting enabled LDAP configuration must pass validation.
The bind password is omitted from settings reads; omit it on PATCH to preserve the stored password.

See [authentication and teams](../authentication/) for the LDAP fields, filter syntax, and synchronization behavior.
Back up settings with the database. Changing a process environment variable does not modify stored LDAP settings.
