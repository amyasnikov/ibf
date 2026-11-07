# Infrabuf overview

Infrabuf manages infrastructure changes through reusable block templates and reviewed Terraform/OpenTofu plans.
Teams own infrastructure and data sources. Owner teams prepare provider types, providers, templates, and scopes.
A scope may be granted to a consumer team, whose members create and manage blocks in that scope.

The usual model is: team → infra and data sources → providers and block templates → scope → blocks.
Owners can keep blocks owner-managed when consumers should not modify them. Use `infrabuf_search` to locate
operations, `infrabuf_describe` to inspect exact inputs, and `infrabuf_execute` to invoke them. Start with small
list pages and fetch detail objects only when needed.
