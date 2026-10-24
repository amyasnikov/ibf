---
title: "Quick start: your first infrastructure change"
weight: 2
---

# Quick start: your first infrastructure change

The platform team owns the company's authoritative DNS server. Application teams need DNS names for their apps.
In this walkthrough, the DNS server is BIND9 running in Docker. Infrabuf updates it with the
[`hashicorp/dns`][dns-provider] Terraform provider, which sends DNS updates signed with a TSIG key. No extra API
service is needed.

Each block is one DNS name with one or more IPv4 addresses. A JavaScript validator rejects a name that another block
in the same scope already uses.

## Before you start

You need:

- A running Infrabuf instance and a superuser account for the initial setup.
- Docker.
- Terraform installed at a known absolute path.
- Network access to the Terraform registry for `hashicorp/dns` version `3.6.2`, and to pull the
  `internetsystemsconsortium/bind9:9.20` image.

See [Installation]({{< relref "installation.md" >}}) if you need an instance.

## Start the DNS server

This container stands in for the owner's real DNS infrastructure. Create a `dns` directory with these files.

`dns/named.conf`:

```text
include "/etc/bind/infrabuf-dns.key";

options {
    directory "/var/cache/bind";
    listen-on { any; };
    listen-on-v6 { none; };
    allow-query { any; };
    recursion no;
};

zone "apps.example.test" {
    type primary;
    file "/etc/bind/zones/apps.example.test.zone";
    journal "/var/cache/bind/apps.example.test.jnl";
    allow-update { key "infrabuf-dns"; };
};
```

`dns/zones/apps.example.test.zone`:

```text
$TTL 300
@   IN SOA ns1.apps.example.test. hostmaster.apps.example.test. (
        2026102401 ; serial
        3600       ; refresh
        900        ; retry
        604800     ; expire
        300 )      ; minimum
    IN NS ns1.apps.example.test.
ns1 IN A 127.0.0.1
```

Generate the TSIG key that Infrabuf uses to sign its updates:

```sh
docker run --rm --entrypoint tsig-keygen internetsystemsconsortium/bind9:9.20 -a hmac-sha256 infrabuf-dns \
  > dns/infrabuf-dns.key
```

Start the server:

```sh
docker run -d --name owner-dns \
  -p 127.0.0.1:5353:53/udp -p 127.0.0.1:5353:53/tcp \
  -v "$PWD/dns/named.conf:/etc/bind/named.conf:ro" \
  -v "$PWD/dns/infrabuf-dns.key:/etc/bind/infrabuf-dns.key:ro" \
  -v "$PWD/dns/zones/apps.example.test.zone:/etc/bind/zones/apps.example.test.zone:ro" \
  internetsystemsconsortium/bind9:9.20
```

Port 5353 avoids conflicts with a resolver already listening on port 53. Check that the zone loads:

```sh
docker exec owner-dns dig @127.0.0.1 apps.example.test SOA +short
```

Find the TSIG secret in the key file. You will paste it into the provider configuration later:

```sh
grep secret dns/infrabuf-dns.key
```

## Create the owner and consumer teams

Sign in as the superuser and open **Teams** in the administration navigation.

1. Choose **Create team**. Set **Short name** to `platform` and **Full name** to `Platform team`.
   Enable **Allow creating infra**, then create the team.
2. Open the team's detail page and use **Add member** to add your account.
3. Create another team with **Short name** `app` and **Full name** `Application team`.
   Leave **Allow creating infra** disabled for this team.
4. Add your account to `app` too, so the consumer scope appears in your home view.

A superuser bypasses team permission checks. To try the consumer restrictions, create a regular user in **Users**,
add it only to `app`, and sign in as that user when you add a block.

## Create the infrastructure

Open **Home → Provide**, then choose **Create Infra**.

| Setting | Value |
| --- | --- |
| Owning team | `platform` |
| Name | `dns` |
| Description | `Authoritative DNS for application records` |
| Type | `Terraform` |
| Executable | The absolute Terraform path from installation, such as `/usr/local/bin/terraform`. |
| Deduplication | Prefix, length `3`. |

## Configure the DNS provider

Open the infrastructure's **Provider Types** tab and choose **Create Provider Type**.

| Setting | Value |
| --- | --- |
| Name | `dns` |
| Link | `hashicorp/dns` |
| Version | `3.6.2` |
| Secret overrides | `/update/*/key_secret` |

The `*` matches each `update` entry, so Infrabuf treats its `key_secret` as a secret and masks it in responses.

Creating the type starts a schema synchronization job. Wait for it to complete. If it fails, open the linked job,
check its logs, correct the executable or network issue, then choose **Sync schema** on the provider type's page.

Open the infrastructure's **Providers** tab and choose **Create provider**:

- **Name:** `dns-main`.
- **Provider type:** `dns`.
- **Provider values:** set `update` to this YAML, with your secret in place of the placeholder:

```yaml
update:
  - server: 127.0.0.1
    port: 5353
    key_name: infrabuf-dns.
    key_algorithm: hmac-sha256
    key_secret: "PASTE_THE_SECRET_HERE"
```

## Add the module and validator to a data source

Open **Data Sources** and choose **Create data source**:

- **Owning team:** `platform`.
- **Name:** `dns-modules`.
- **Type:** `Local`.

Open the source and choose **Create file**. Set **Path** to `modules/dns-record/main.tf` and paste this into
**Initial contents**:

```hcl
terraform {
  required_providers {
    dns = {
      source  = "hashicorp/dns"
      version = "3.6.2"
    }
  }
}

variable "hostname" {
  type = string
}

variable "addresses" {
  type = list(string)
}

resource "dns_a_record_set" "record" {
  zone      = "apps.example.test."
  name      = var.hostname
  addresses = var.addresses
  ttl       = 300
}
```

The module hard-codes the zone, so consumers choose a name but cannot choose a zone.

Choose **Create file** again. Set **Path** to `validators/dns-name.js` and paste this into **Initial contents**:

```javascript
function validate(block, context) {
  var answer = context.client.get("/api/v1/scopes/" + block.scope.iD + "/blocks", {
    values__hostname: block.values.hostname,
    size: 2
  });
  if (!answer.ok) {
    return "Cannot check DNS name availability: " + answer.data.detail;
  }
  var taken = answer.data.items.some(function (other) {
    return other.iD !== block.iD;
  });
  if (taken) {
    return "This DNS name is already used in this scope";
  }
}
```

The validator looks for other blocks in the same scope with the same `hostname`. It skips the block being saved, so
editing a block does not conflict with itself. It cannot see records that someone created in the zone by hand.

## Create the block template

Return to the infrastructure's **Block Templates** tab and choose **Create Block Template**.

| Setting | Value |
| --- | --- |
| Name | `dns_record` |
| IaC data source | `dns-modules` |
| Module directory | `modules/dns-record` |
| Use JavaScript validator | Enabled. Choose `dns-modules` and `validators/dns-name.js`. |

Under **Form fields**, choose **Add field** and configure two fields:

| Name | Type | Mode | Verbose name | Other settings |
| --- | --- | --- | --- | --- |
| `hostname` | String | Required | `DNS name` | Regular expression: `^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$` |
| `addresses` | Array | Required | `IPv4 addresses` | Item type: String |

The field names match the module variables. The regular expression accepts one lowercase DNS label, so the validator
can compare names exactly.

## Create and grant a scope

Open the infrastructure's **Scopes** tab and choose **Create Scope**.

| Setting | Value |
| --- | --- |
| Name | `apps` |
| Deduplicator | `app` |
| Granted to team | `app` |
| Default provider | `dns-main` |

The default provider supplies the `dns` provider to the module, so the form has no provider field.

Use one scope per zone. The validator reads only blocks in its own scope, so two scopes could claim the same name.

Members of `app` can now manage blocks and run diff/apply in this scope. The `platform` team keeps ownership of the
infrastructure, provider, template, and scope configuration.

## Create a block

Open **Home → Consume** and choose `apps` under `dns`. If you created a separate consumer account, sign in with it now.

On the scope's **Blocks** page, choose **Add Block**:

- **Name:** `checkout`.
- **Block Template:** `dns_record`.
- **DNS name:** `checkout`.
- **IPv4 addresses:** `10.20.0.5`, then choose **Add item** and enter `10.20.0.6`.

Save the block. Its stored name is `appcheckout`, with the scope deduplicator added as a prefix.

Next, add a second block named `checkout-legacy` with **DNS name** `checkout`. Saving it fails with
"This DNS name is already used in this scope."

A new block has status **New**. Saving it records the intended configuration. It does not create a DNS record.

## Review the diff

Choose **Diff & apply** with no blocks selected to calculate a diff for the entire scope. Wait for the job to finish.

The plan should propose one record: `module.appcheckout.dns_a_record_set.record` with name `checkout`, zone
`apps.example.test.`, and both addresses. The summary should read `Plan: 1 to add`. Check that the plan contains only
this creation.

## Apply the reviewed changes

Type `apply` into the confirmation field, then choose **Apply plan**. Wait for the job to complete successfully.

Infrabuf calculates a fresh plan before applying and checks that it matches the reviewed changes. If it reports that
infrastructure changed since the diff was calculated, choose **Calculate a new diff**, review the new plan, and
confirm again.

After a successful apply, the block's status becomes **Applied**. Confirm the record on the DNS server:

```sh
docker exec owner-dns dig @127.0.0.1 checkout.apps.example.test A +short
```

The output lists `10.20.0.5` and `10.20.0.6`, in either order. Run **Diff & apply** again: there should be nothing to
apply.

## Make another change

Edit the `checkout` block, remove `10.20.0.6` from **IPv4 addresses**, and save. The block becomes **Changed**.
Calculate a new diff. The plan updates the existing record in place and removes one address. Apply it, then run the
`dig` command again. Only `10.20.0.5` remains.

This is the normal consumer loop: **provision → diff → apply**. Provisioning records the intended configuration;
applying changes the DNS server.

## What to read next

Read [Core concepts and entity relationships]({{< relref "concepts.md" >}}) to understand the objects you just created.
Continue with [Preparing infrastructure](../../preparing-infrastructure/) to build reusable templates, or
[Using infrastructure](../../using-infrastructure/) for block workflows, filters, and jobs.
For the validator's rules and client API, see [Block validation](../../advanced/block-validation/).
[Advanced topics](../../advanced/) and [Administration](../../administration/) provide the deeper references.

[dns-provider]: https://registry.terraform.io/providers/hashicorp/dns/3.6.2/docs
