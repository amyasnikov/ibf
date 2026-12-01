# Permissions for MCP operations

MCP requests use the permissions of the user who owns the token. Token grants and product permissions both apply.
An owner team manages infrastructure configuration and its scopes, and can manage owner-managed blocks. A team granted
a scope can manage consumer blocks and run the workflows its scope access allows. Data sources belong to a team;
the team manages its own data sources and files. Site administration requires a superuser.

Token grants allow these categories of operations.

| Grant | Examples |
| --- | --- |
| Write | Create, update, and delete records, including any schema sync that the write starts automatically. |
| Workflows | Calculate diffs, discover or import resources, cancel jobs, and run manual syncs. |
| Apply | Apply an exact reviewed plan after explicit user approval. |

A token without grants can search, describe, read guides, and execute GET operations the owner can access.
Use list results to discover accessible records. A successful discovery tool call does not imply access to
execute every operation it lists. Authorization errors contain a REST-style code and category.
