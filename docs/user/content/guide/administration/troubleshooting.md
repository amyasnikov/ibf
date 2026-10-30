---
title: "Operational troubleshooting"
weight: 7
---

# Troubleshooting

Start with the failed action, its API error or job result, and the server/worker logs. Distinguish a failed form save
from a failed background operation; they run different checks and require different recovery.

## Server or UI unavailable

Check the database URL, process exit logs, bind address, port, and reverse proxy routes. The default bind address is
loopback, so a container needs an appropriate externally reachable bind such as `0.0.0.0:8009`.
`/api/health` only checks HTTP responsiveness. If API routes work but the UI is missing, verify that the executable
was built with `make build-prod` and contains the frontend assets.

For cross-origin browser failures, check `IBF_CORS_ORIGINS`, the exact origin, credentialed requests, and browser
cookie handling. CORS is not an alternative to authenticating API calls.

## Login or access denied

For 401, verify credentials/session expiration or bearer token expiration and revocation. An Authorization header
selects bearer authentication and prevents cookie fallback. Remove an unintended invalid header when using sessions.

For 403, check current team memberships, ownership, scope grants, and token `read_only`. A superuser's read-only token
still cannot schedule jobs or change entities. A **Mine** view is filtered by team membership even for superusers.

LDAP provider failures can produce the same caller-facing invalid-credentials error as a bad password. Read server
logs and verify bind access, base DNs, filters, attributes, admitted groups, and TLS trust. External users need at
least one admitted team. Use the local administrator for configuration recovery.

## A job stays pending, or an entity stays locked

Confirm that a worker is running against the same database, can consume jobs, and has free concurrency slots.
`runweb` alone supplies no worker. Read the linked job rather than scheduling repeated conflicting operations.

After a crash or interrupted operation, use job cancellation if it remains pending/running and recovery requires
releasing its lock. Cancellation requests termination and releases the application lock; it does not undo external
changes. Check provider reality and scope state, then calculate a fresh diff before applying again.
Do not delete database lock fields or state as a routine recovery procedure.

## Git source sync fails or files are missing

Check repository URL, branch, username/password, worker network access, and include patterns. URLs must be HTTP(S),
not SSH. An empty include-pattern list imports no files. Synchronization removes files that disappeared or became
excluded, so include required scripts/templates as well as `.tf` files. Inspect the imported files and module path.

## Validation fails

Read the highlighted field errors. Check field type, mode, bounds, choices/regex, and relation IDs. Template and field
names cannot contain spaces; template names also cannot contain hyphens. Required values are checked before the
custom validator runs.

For JavaScript, confirm that the referenced file exists and defines `validate`, that the result is falsy on success,
and that computed fields are declared. Use `context.userContext` and supported client routes; no Node/browser APIs
are supplied. Client calls have a limit of 20 per validation and JavaScript has a one-second execution limit.
See [validation](../../advanced/block-validation/) for examples.

## Terraform diff/apply fails

- **Executable unavailable:** install the configured binary at its exact absolute path on every worker.
- **Initialization/schema failure:** check provider source/version, registry access, module files, and compatibility.
- **Authentication failure:** check configured provider values. Arbitrary worker environment variables are not
  forwarded to Terraform by the default adapter.
- **Missing module input/output or provider alias:** compare form names, accessors, and provider bindings with the
  module.
- **Plan changed:** calculate and review a new diff; apply does not accept a different meaningful plan digest.
- **Provider configuration not present:** ask the owner to restore the provider identified by the error, with its
  original name and source. Infrabuf renders all infrastructure providers even after their last block is deleted.

A failed apply can have partial effects; an import can partially succeed. Preserve state and inspect actual results
before retrying. Never assume a failed job means no resource changed. After any targeted operation, use a whole-scope
diff to assess remaining changes. [Jobs](../../using-infrastructure/jobs/) explains status and cancellation details.
