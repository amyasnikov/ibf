# Authorization and Permission Model

## Requirements

Users are either superusers or members of some team where permissions apply.
Superusers bypass membership checks. Infra creation requires the owning team to have `allow_create_infra=true`.
Only superusers can change this team setting; new teams default to `false`.

Team is a group of users (a user typically should be in one team only but exceptions may apply) and the main subject of permissions.

- Team can own Infra. This means all the members of the team have FULL access to all Infra-related entities (providers, scopes, block templates and so on)

- Team can own data sources. Data sources are used to set up block templates.

- Team can grant another team control over an infra scope. The consumer team can manage ordinary blocks;
  owner-managed blocks remain under infra owner control.

- Only superusers can create/delete users, assign them to team(s), update another user's email/password, or update superuser status. Users can update their own email and password.


Read permission rules implemented in the code:

All entity REST routes are protected by authentication middleware unless auth is disabled. The rules below describe the additional read authorization checks after authentication.

- API tokens: creation requires session authentication and creates a token for the caller.
  Owners can list, read, and delete their own tokens; superusers can list, read, and delete all tokens.
  Bearer authentication inherits the owner's current read permissions. Mutating requests also need a token grant,
  including for superusers: `allow_apply` for planned applies, `allow_workflows` for other manually started
  workflows and job cancellation, and `allow_write` for everything else. Bearer requests can never create tokens or
  change passwords, and creating users needs a token with all three grants.
  Session authentication is unaffected. Token secrets are returned only at creation. Over MCP, the same
  transport-neutral grant check rejects execution without the grant the catalog operation declares (the same as
  its REST route), including background-job scheduling. Tokens can still search, read guides, and execute GET
  operations without these grants. MCP accepts bearer tokens only and never authenticates session cookies.

- Users: list and get-by-id are available to any authenticated user.

- Teams: list, get-by-id, and list team members are available to any authenticated user.

- Jobs: list is available to any authenticated user. Detail, deletion preview, cancellation, and deletion
  require membership in one of the owner teams captured when the job was scheduled. Superusers bypass
  this check. Data-source and provider-schema jobs belong to the source entity's owner team; diff/apply
  jobs belong to the infra owner and scope consumer teams.

- Infras: list and get-by-id are available to any authenticated user. The list endpoint accepts `mine=true` to
  return only infras owned by the caller's teams. This team-relative filter also applies to superusers.

- Infra scopes: list and get-by-id are available to any authenticated user. The list endpoint accepts `mine=true`
  to return scopes owned by or granted to the caller's teams. This team-relative filter also applies to
  superusers.

- Data sources: global list returns data sources readable by the caller — owned by the caller's teams or shared
  via consumer scopes (the same rule as get-by-id). `mine=true` restricts the list to data sources owned by the
  caller's teams and applies to superusers too; `team` filters by owner team ID within the visible results.
  Get-by-id requires the caller to be a superuser, a member of the team that owns the data source, or a member
  of any team granted access to any scope in an infra that references the data source via `infra_data_sources`.

- Data files: list for a data source and get-by-id require the caller to be a superuser, a member of the team that owns the parent data source, or a member of any team granted access to any scope in an infra that references the parent data source via `infra_data_sources`.

- Provider types: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any scope in that infra.

- Providers: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any scope in that infra.

- Provider sync: reading or changing configuration and starting a job require infra ownership. The source must belong
  to the infra owner team. Inventory files follow the data source's file access permissions.

- Block templates: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a member of any team granted access to any scope in that infra.

- Blocks: list for an infra and get-by-id require the caller to be a superuser, a member of the infra owner team, or a
  member of any team granted access to any scope in that infra. Deletion preview requires the caller to be a
  superuser, a member of the infra owner team, or a member of the team granted access to the block's scope.

- Saved filters: list and get-by-id require infra ownership or scope-consumer membership. Owner filters can only be
  created and managed by the infra owner. Consumer filters can be created and managed by either the infra owner or the
  scope consumer. Only the infra owner can transfer a filter to owner control.

- Owner-managed blocks: only infra owners and superusers can create blocks with `owner_managed=true`, or edit/delete
  them. Consumers retain read and deletion-preview access. The flag cannot be updated. Owner-managed blocks can
  depend only on other owner-managed blocks in the same scope; ordinary blocks may depend on either kind.

- Audit history: the global list is restricted to superusers. A scope's list requires infra ownership or membership
  in the scope consumer team, and a team's list requires membership in that team; superusers bypass these checks.
  Lists expose metadata only, never diffs or parameters.
  Block-entry detail follows current block-read permissions; scope execution detail requires current infra ownership
  or scope-consumer membership. When the object no longer exists, current membership in a reader team recorded with
  that entry grants access; superusers also retain access. A live-object denial never falls back to historical teams.
  Deleted scopes cannot be listed through their scope route, but their history remains in the global list.
  Infra, scope, block template, provider, and provider type entries record the infra owner team as reader. An infra
  team transfer records both the previous and the new owner team.
