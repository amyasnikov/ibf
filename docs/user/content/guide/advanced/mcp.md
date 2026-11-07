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

Configure a Streamable HTTP connection to your Infrabuf URL and pass the token as a bearer credential. For clients
that use JSON configuration, the shape is typically:

```json
{
  "mcpServers": {
    "infrabuf": {
      "url": "https://infrabuf.example.com/mcp",
      "headers": {
        "Authorization": "Bearer ${INFRABUF_TOKEN}"
      }
    }
  }
}
```

Consult your client's documentation for environment-variable expansion and secret storage. Use HTTPS and do not
commit the token. MCP does not accept browser session cookies.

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

For infrastructure changes, read [Provision → diff → apply](../../using-infrastructure/provision-diff-apply/).
Calculate a diff, poll its job, review the result, and apply that exact plan. Do not treat scheduling a job as proof
that it completed. See [jobs and results](../../using-infrastructure/jobs/) for interruption and recovery guidance.
