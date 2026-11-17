---
title: "MCP for AI agents"
weight: 7
---

# MCP for AI agents

Infrabuf provides a Model Context Protocol endpoint at `/mcp`. MCP clients can discover and use the same protected
infrastructure and administration operations as the REST API without exposing a separate tool for every route.

## Create a token

Create an API token through **API tokens** in the user menu, as described in [API access and tokens](../api-access/).
Copy the secret when it is shown. Any token can discover operations and read data. Changing objects requires the
`write` grant; scheduling diffs, imports and syncs or cancelling jobs requires `workflows`; applying a reviewed plan
requires `apply`. Tokens cannot be created, listed, read, or revoked through MCP.

## Configure a client

Add Infrabuf as a Streamable HTTP server at `https://infrabuf.example.com/mcp` and pass the token as a bearer
credential. Export the token as `INFRABUF_TOKEN` first, then pick your agent:

{{< tabs >}}

{{% tab "Claude Code" %}}
Register the server from the command line:

```sh
export INFRABUF_TOKEN=<your token>
claude mcp add --transport http infrabuf https://infrabuf.example.com/mcp \
  --header "Authorization: Bearer $INFRABUF_TOKEN"
```

Or commit a project-scoped `.mcp.json`. Claude Code expands `${INFRABUF_TOKEN}` when it starts, so the secret stays out
of the file:

```json
{
  "mcpServers": {
    "infrabuf": {
      "type": "http",
      "url": "https://infrabuf.example.com/mcp",
      "headers": {
        "Authorization": "Bearer ${INFRABUF_TOKEN}"
      }
    }
  }
}
```

Run `/mcp` inside Claude Code to check that `infrabuf` is connected.
{{% /tab %}}

{{% tab "Codex" %}}
Add the server to `~/.codex/config.toml`. `bearer_token_env_var` names the environment variable holding the token, so
the secret is never written to the file:

```toml
[mcp_servers.infrabuf]
url = "https://infrabuf.example.com/mcp"
bearer_token_env_var = "INFRABUF_TOKEN"
```

Run `codex mcp list` to confirm the server is registered, or `/mcp` inside a Codex session to see its tools.
{{% /tab %}}

{{% tab "OpenCode" %}}
Add a remote server to `opencode.json` in your project, or to `~/.config/opencode/opencode.json` for all projects.
OpenCode substitutes `{env:INFRABUF_TOKEN}` from the environment:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "infrabuf": {
      "type": "remote",
      "url": "https://infrabuf.example.com/mcp",
      "enabled": true,
      "headers": {
        "Authorization": "Bearer {env:INFRABUF_TOKEN}"
      }
    }
  }
}
```

Run `opencode mcp list` to check the connection.
{{% /tab %}}

{{% tab "Cursor" %}}
Add the server to `.cursor/mcp.json` in your project, or to `~/.cursor/mcp.json` for all projects. Cursor expands
`${env:INFRABUF_TOKEN}`:

```json
{
  "mcpServers": {
    "infrabuf": {
      "url": "https://infrabuf.example.com/mcp",
      "headers": {
        "Authorization": "Bearer ${env:INFRABUF_TOKEN}"
      }
    }
  }
}
```

Open **Settings → Tools & MCP** and make sure `infrabuf` is enabled.
{{% /tab %}}

{{< /tabs >}}

Other clients use a similar shape: a Streamable HTTP URL plus an `Authorization: Bearer` header. Consult your client's
documentation for environment-variable expansion and secret storage. Use HTTPS and do not commit the token. MCP does
not accept browser session cookies.

## Discover and execute operations

The server has four tools:

1. `infrabuf_search` finds operation IDs by purpose, entity, action, route, or keyword.
2. `infrabuf_describe` returns the operation's path, query and body schemas, plus workflow notes.
3. `infrabuf_execute` accepts `{operation, id?, query?, body?}`. `id` is the route's single path ID; query filters
   accept scalar values or arrays, and `body` uses the same JSON fields as REST.
4. `infrabuf_docs` lists or reads `overview`, `provide`, `consume`, and `api` guides. Clients with resource support
   can instead read `infrabuf://docs/<topic>`.

Use small list pages and fetch details only when necessary. Domain and permission failures are tool errors carrying
`code`, `category`, `detail`, and optional `extra`; invalid or revoked credentials fail the HTTP connection instead.

When a change is recorded in the audit log, the result also links to the
[changelog](../../using-infrastructure/changelog/) of the token owner at `/admin/users/<id>/changelog`, filtered to
entries created since that change. The link names the owner, so it shows the token's changes even when your browser
is signed in as someone else; reading another user's changelog requires a superuser, otherwise the page asks you to
sign in as the owner. Agents are told to end a task that changed data with the link from its first change, so you
can review everything they did in one place. Changes to users, teams, settings, saved filters and jobs are not
audited and carry no link. The link uses `IBF_PUBLIC_URL` when the administrator set it, otherwise the address the
agent connected to; see [Configuration reference](../../administration/configuration/).

For infrastructure changes, read [Provision → diff → apply](../../using-infrastructure/provision-diff-apply/).
Calculate a diff, poll its job, review the result, and apply that exact plan. Do not treat scheduling a job as proof
that it completed. See [jobs and results](../../using-infrastructure/jobs/) for interruption and recovery guidance.
