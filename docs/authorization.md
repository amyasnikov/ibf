# Authorization and Permission Model

## Requirements

Users are either superusers (everything is allowed) or members of some team where permissions apply.

Team is a group of users (a user typically should be in one team only but exceptions may apply) and the main subject of permissions.

- Team can own Infra. This means all the members of the team have FULL access to all Infra-related entities (providers, tenants, block templates and so on)

- Team can own data sources. Data sources are used to set up block templates.

- Team can grant other team government over an instance of infra tenant. This means the guest team has full control over child entities of an infra tenant like block and dependency.

- Only superusers can create other users and assign them to team(s)


Read permission rules implemented in the code:

All entity REST routes are protected by authentication middleware unless auth is disabled. The rules below describe the additional read authorization checks after authentication.

- Users: list and get-by-id are available to any authenticated user.

- Teams: list, get-by-id, and list team members are available to any authenticated user.

- Jobs: list and get-by-id are available to any authenticated user.

- Infras: list and get-by-id are available to any authenticated user. The list endpoint accepts filters, including `team_id`, but the service does not scope results to the caller's teams.

- Infra tenants: list and get-by-id are available to any authenticated user. The list endpoint accepts an `infra_id` filter, but the service does not require infra ownership or tenant grant for reads.

- Data sources: list for a team and get-by-id require the caller to be a superuser or a member of the team that owns the data source. For list, the team is the `team_id` path parameter.

- Data files: list for a data source and get-by-id require the caller to be a superuser or a member of the team that owns the parent data source.

- Provider types: list for an infra requires the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any tenant in that infra. Get-by-id uses the same authorizer in service code, but the permission repository has no "any grantee" lookup for provider types; in practice, superusers and infra owners can read provider types by id, while tenant-grantee reads by id are not successfully authorized by the current implementation.

- Providers: list for an infra requires the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any tenant in that infra. Get-by-id uses the same authorizer in service code, but the permission repository has no "any grantee" lookup for providers; in practice, superusers and infra owners can read providers by id, while tenant-grantee reads by id are not successfully authorized by the current implementation.

- Block templates: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any tenant in that infra.

Block instances are omitted here because their REST read API is not implemented.
