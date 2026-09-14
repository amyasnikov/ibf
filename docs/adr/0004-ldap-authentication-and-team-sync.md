# ADR 0004: Integrate LDAP authentication with team synchronization

- Status: Accepted
- Date: 2026-09-14

## Context

IaCinator must support LDAP authentication and derive application team membership from LDAP groups while retaining
local users and teams. LDAP schemas differ, and the database-managed configuration includes a write-only bind password,
so authentication, mapping, and partial settings updates need explicit contracts.

## Decision

### Authentication and synchronization

Users and teams have an `identity_source` of `local` or `ldap`. Existing users authenticate through their stored source;
unknown usernames use LDAP. A local user therefore takes precedence over an LDAP user with the same username.

LDAP authentication binds with the service account, finds exactly one user using the configured filter, reads the
configured username and email attributes, and binds as that user to verify the password. It then rebinds as the service
account and finds the user's groups. **A user with no selected groups cannot log in.**

On each successful LDAP login, IaCinator creates a new LDAP user or updates an existing user's email, creates missing
teams, and reconciles that user's memberships in one transaction. The session is created only after synchronization
succeeds. There is no background synchronization.

`ldaps://` uses TLS and the system trust store, optionally extended by a configured CA certificate. `ldap://` is also
supported, without automatic StartTLS. Request cancellation closes the LDAP connection.

### Filters, group mapping, and recursion

LDAP filters are Go templates. User filters must contain `{{username}}`; team filters must contain `{{username}}` or
`{{member_dn}}`; recursive team filters must contain `{{member_dn}}`. Substituted values are LDAP-escaped and rendered
filters are validated before use.

Each selected group maps to one team:

| LDAP value | Team field |
| --- | --- |
| Group DN | `external_id` |
| Configured group name attribute | Initial `full_name` |
| LDAP provider | `identity_source = "ldap"` |

Teams are matched by `(identity_source, external_id)`, which is unique for non-empty external IDs. The initial
`short_name` is generated from the group name and a deterministic DN-derived suffix. A short-name conflict skips the new
team and its membership without failing login. Existing team names are not updated during synchronization.

`teams.match_regex` selects groups. An empty value matches all groups. `teams.regex_applies_to` selects the input:

- `external_id`: the group DN.
- `full_name`: the configured group name attribute.

Non-recursive mode performs one group search for the user. Recursive mode follows parent groups breadth-first, using
normalized DNs to prevent duplicates and cycles. Unmatched groups are still traversed so matching parents remain
discoverable. This avoids vendor-specific recursive matching rules and reliance on a user `memberOf` attribute.

### Application settings

One LDAP configuration is stored as JSON in a singleton settings row and loaded for each LDAP authentication attempt,
so changes do not require a restart.

`GET /api/v1/settings` and `PATCH /api/v1/settings` are restricted to superusers. PATCH recursively merges pointer-based
request fields: omitted fields are preserved, while explicit `false` and empty strings replace stored values. The merged
settings are validated before saving.

LDAP-specific validation is skipped when LDAP is disabled. When enabled, required fields, URLs, certificates, DNs,
attribute names, filters, the regular expression, and its apply mode are validated. The bind password is accepted by
PATCH but never returned by GET. It is stored without application-level encryption, as established by ADR 0003.

### Example LDAP settings

```json
{
  "ldap": {
    "enabled": true,
    "url": "ldaps://ldap.example.com:636",
    "ca_certificate": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----",
    "bind_dn": "cn=svc-iacinator,ou=services,dc=example,dc=com",
    "bind_password": "replace-me",
    "user": {
      "base_dn": "ou=people,dc=example,dc=com",
      "filter": "(&(objectClass=inetOrgPerson)(uid={{username}}))",
      "username_attribute": "uid",
      "email_attribute": "mail"
    },
    "teams": {
      "base_dn": "ou=groups,dc=example,dc=com",
      "filter": "(&(objectClass=groupOfNames)(member={{member_dn}}))",
      "name_attribute": "cn",
      "match_regex": "^cn=iac-",
      "regex_applies_to": "external_id",
      "recursive": true
    }
  }
}
```

## Consequences

- LDAP availability and synchronization success become login dependencies for LDAP users.
- A DN is portable across LDAP implementations but changes when a group is moved or renamed, creating a new team.
- Existing LDAP teams are not renamed or deleted. Removed, moved, renamed, or filtered-out groups leave stale teams and
  their owned resources; memberships remain stale until each affected user logs in.
- The database and backups contain the plaintext LDAP bind password and must be protected.

## Alternatives considered

- Vendor-specific immutable IDs such as `objectGUID` or `entryUUID` survive DN changes but reduce portability.
- A separate mapping table supports more complex mappings but is unnecessary for one LDAP group per team.
- Background synchronization could remove login-time staleness but adds scheduling and lifecycle complexity.
