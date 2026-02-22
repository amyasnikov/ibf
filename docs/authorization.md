# Authorization and Permission Model

## Requirements

Users are either superusers (everything is allowed) or members of some team where permissions apply.

Team is a group of users (a user typically should be in one team only but exceptions may apply) and the main subject of permissions.

- Team can own Infra. This means all the members of the team have FULL access to all Infra-related entities (providers, tenants, block templates and so on)

- Team can own data sources. Data sources are used to set up block templates.

- Team can grant other team government over an instance of infra tenant. This means the guest team has full control over child entities of an infra tenant like block and dependency.

- Only superusers can create other users and assign them to team(s)


Read permission rules:

- List of teams is public. List of users is public. Team's own infra list is public. List of infra tenants is public. All the other entities are forbidden to see by default.

- Guest team is able to read all the objects bound to the underlying infra

- If you own an infra, you can see everything related to that infra including everything related to attached tenants.
