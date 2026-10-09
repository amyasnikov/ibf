---
title: "Users, teams, and authentication"
weight: 3
---

# Authentication and teams

Infrabuf supports local accounts and LDAP password authentication. Browser login creates an HTTP-only session cookie;
API integrations can use [API tokens](../../advanced/api-access/). Team membership determines ownership and scope
access.

## Local accounts and sessions

Create the first administrator with `addsuperuser`. Superusers can create local users, manage teams and memberships,
and change another user's credentials or superuser status. Users can update their own email and password.
Local passwords must contain at least eight characters and are stored as bcrypt hashes.

Sessions expire after 30 days with the current fixed lifetime. Logout deletes the current session and clears its
cookie; it does not revoke every session or API token owned by the user. Protected requests load the current user,
so authorization uses current account and team information rather than a frozen login-time permission set.

## LDAP configuration

Configure LDAP as a superuser in **Settings**. LDAP settings are stored in the database.

| Field group | Required configuration when enabled |
| --- | --- |
| Connection | `url`, `bind_dn`, `bind_password`; optional `ca_certificate`. |
| User search | `base_dn`, `filter`, `username_attribute`, `email_attribute`. |
| Team search | `base_dn`, `filter`, `name_attribute`; optional matching/recursive settings. |

URLs use `ldap://` or `ldaps://` with a hostname, without credentials, a path, query, or fragment.
A custom PEM CA certificate requires `ldaps://`. The LDAP adapter does not supply a StartTLS configuration switch;
choose the connection mode your deployment requires.

Filters are Go templates using functions that LDAP-escape substituted values. A common user filter is:

```text
(&(objectClass=person)(uid={{username}}))
```

For groups that store member DNs:

```text
(&(objectClass=groupOfNames)(member={{member_dn}}))
```

The user filter must use `{{username}}`. A team filter must use `{{username}}` or `{{member_dn}}`;
recursive group search requires `{{member_dn}}`, since it also searches for groups containing other groups.
Adapt object classes, attributes, and base DNs to your directory; these examples are not universal directory schemas.

`match_regex` can limit admitted teams by `external_id` (the group DN) or `full_name` (the configured name attribute),
selected with `regex_applies_to`. `recursive` follows parent-group membership and avoids repeated groups.
The bind account must be able to read the user and group entries required by these searches.

## Login and synchronization

An existing local account authenticates locally. Existing LDAP accounts authenticate through the configured identity
provider; an unknown username can be discovered through it. A successful external identity must include at least one
admitted group: external users with no teams are rejected.

LDAP login creates or updates the local representation of the external user and teams and reconciles that user's
LDAP memberships. It is login-driven synchronization, not a periodic full-directory import. LDAP teams carry their
identity source and external ID; application ownership and grants refer to their database IDs.

Use local administrator access to configure application permissions, including `allow_create_infra` on imported teams.
LDAP synchronization does not grant infrastructure creation automatically. Changes in the directory are reflected
when the relevant user logs in again, not by continuous LDAP checks on every session request.

## Diagnose authentication

Wrong credentials and provider failures can both appear as **invalid credentials** to the caller. Inspect server logs
for the provider-side reason. Check bind access, base DNs, rendered filters, returned attributes, admitted groups, and
TLS trust. A readable user entry is insufficient if no matching group is admitted.

Keep a local administrator account available for LDAP recovery. Protect the stored bind credentials and database
backups. The current cookie lacks the Secure attribute; see [deployment](../deployment/) for the proxy requirement.
