# Authorization and Permission Model

## Requirements

Two main entities all the permissions spin around - Infra and InfraTenant.


Infra-based permissions:
- infra admin: is able to share infra permissions with other users/groups. Is able to delete infra. This is the default permission when a user creates new infra.
- All the other users are able to just view infra and attached tenants, but not the other objects

Tenant-based permissions (tenant member):
 - CRUD for attached blocks and dependencies
 - read all objects for attached infra (like providers and provider types)


Of course there is superadmin permission which allows everything


## Implementation

We should have at least 2 kinds of Permission object in the database:

1. Infra admin. Permission is bound to one specific Infra object. This gives full control over all infra-related entities + an option to grant permissions (infra admin or tenant member)
2. Tenant member. This gives full control under one specific infra tenant + RO permissions for the underlying infra.
