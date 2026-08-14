# Authorization and Permission Model

## Requirements

Users are either superusers (everything is allowed) or members of some team where permissions apply.

Team is a group of users (a user typically should be in one team only but exceptions may apply) and the main subject of permissions.

- Team can own Infra. This means all the members of the team have FULL access to all Infra-related entities (providers, tenants, block templates and so on)

- Team can own data sources. Data sources are used to set up block templates.

- Team can grant other team government over an instance of infra tenant. This means the guest team has full control over child entities of an infra tenant like block and dependency.

- Only superusers can create/delete users, assign them to team(s), update another user's email/password, or update superuser status. Users can update their own email and password.


Read permission rules implemented in the code:

All entity REST routes are protected by authentication middleware unless auth is disabled. The rules below describe the additional read authorization checks after authentication.

- Users: list and get-by-id are available to any authenticated user.

- Teams: list, get-by-id, and list team members are available to any authenticated user.

- Jobs: list is available to any authenticated user. Detail, deletion preview, cancellation, and deletion
  require membership in one of the owner teams captured when the job was scheduled. Superusers bypass
  this check. Data-source and provider-schema jobs belong to the source entity's owner team; diff/apply
  jobs belong to the infra owner and tenant grantee teams.

- Infras: list and get-by-id are available to any authenticated user. The list endpoint accepts filters, including `team_id`, but the service does not scope results to the caller's teams.

- Infra tenants: list and get-by-id are available to any authenticated user. The list endpoint accepts an `infra_id` filter, but the service does not require infra ownership or tenant grant for reads.

- Data sources: list for a team requires the caller to be a superuser or a member of the team that owns the data source. Get-by-id requires the caller to be a superuser, a member of the team that owns the data source, or a member of any team granted access to any tenant in an infra that references the data source via `infra_data_sources`.

- Data files: list for a data source and get-by-id require the caller to be a superuser, a member of the team that owns the parent data source, or a member of any team granted access to any tenant in an infra that references the parent data source via `infra_data_sources`.

- Provider types: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any tenant in that infra.

- Providers: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any tenant in that infra.

- Block templates: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any tenant in that infra.

- Blocks: list for a tenant and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of the team granted access to that tenant. List for a block template requires the caller to be a superuser or a member of the infra owner team.
