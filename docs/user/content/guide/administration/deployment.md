---
title: "Production deployment"
weight: 1
---

# Deployment

Infrabuf runs a web server and a background worker against PostgreSQL. The production build embeds the React UI in
the Go executable. Workers execute the Terraform binary selected on each infrastructure and import Git source files.

## Build and initialize

From the repository root, run `make build-prod` with the repository's Go and frontend build requirements installed.
The result is `dist/infrabuf`. The build generates OpenAPI, builds the frontend, and embeds its assets; a backend-only
build does not ensure the production UI is present. See [installation](../../getting-started/installation/) for setup.

Supply the database URL through `IBF_DBURL` in your process environment or secret management system. Initialize:

```sh
./dist/infrabuf migrate up
./dist/infrabuf addsuperuser --username admin --email admin@example.com --password 'replace-this-password'
```

Use an actual private password, not the example. The password is a CLI argument, so account for shell history and
process visibility when provisioning the administrator. The CLI requires username and password; email is optional.

## Run together or separately

A single process can run both components and migrate before startup:

```sh
./dist/infrabuf run --bind 127.0.0.1:8009 --maxparallel 4
```

For independent lifecycles, migrate once, then launch these as separate supervised processes with the same database:

```sh
./dist/infrabuf runweb --bind 127.0.0.1:8009
./dist/infrabuf runworker --maxparallel 4
```

`runweb` and `runworker` do not apply migrations. Use your process supervisor to restart failed processes and retain
logs. A web server without a worker can accept operations that remain pending indefinitely.

## Network and worker access

The server speaks HTTP. Put it behind your HTTPS reverse proxy and forward both the UI and `/api/` paths.
Serve the application at the origin root; the frontend uses root-relative API routes. If it runs in a container,
bind to `0.0.0.0:8009` and control access through the container/network/proxy configuration.

The current session cookie is HTTP-only but is set without the Secure attribute. HTTPS deployment does not change
that application behavior automatically; configure your proxy's cookie policy where required. For a separate browser
origin, configure explicit [CORS origins](../configuration/) and test cookie behavior.

Workers need the configured executable at the same absolute path, writable temporary storage, access to PostgreSQL,
and network access to Git repositories, provider installation sources, and managed service APIs. Source files and
scope state are stored in the database; local materialized modules and working directories are temporary.

Terraform receives only selected worker environment variables, not the complete process environment. Configure
provider authentication deliberately; see [configuration](../configuration/).

## Check the deployment

`GET /api/v1/health` returns `{"healthy":true}`. This is an HTTP availability check, not proof that workers, database
operations, Git authentication, or a Terraform plan work. Sign in, open the UI, and run the quick-start diff/apply
in a test scope. Verify job completion and state persistence before admitting production workloads.

The `development/` Compose stack is for development, with development tooling and fixtures. It is not a production
orchestration configuration. Maintain your deployment manifests and backup policy for your environment.
