---
title: "Quick start: your first infrastructure change"
weight: 2
---

# Quick start: your first infrastructure change

The scenario: the platform team manages the company's DNS server. Application teams need DNS records for their apps.

In this guide, the platform team uses Infrabuf to turn its DNS server into a self-service tool. Application teams
can create and update DNS records for their apps without asking the platform team each time. The platform team
sets the rules and stays in control of what teams can provision.

## Before you start

You need:

- A running Infrabuf instance and a superuser account for the initial setup.
- Docker.
- Terraform installed at a known absolute path.
- Network access to the Terraform registry for `hashicorp/dns` version `3.6.2`, and to pull the
  `internetsystemsconsortium/bind9:9.20` image.

See [Installation]({{< relref "installation.md" >}}) if you need an instance.

## Start the DNS server

Infrabuf needs infrastructure to manage. For this guide, we'll run a DNS server in Docker to stand in for the
platform team's server. Later, application teams will use Infrabuf to create and update records on it.

Create a `dns` directory with these files.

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

zone "example.com" {
    type primary;
    file "/etc/bind/zones/example.com.zone";
    journal "/var/cache/bind/example.com.jnl";
    allow-update { key "infrabuf-dns"; };
};
```

`dns/zones/example.com.zone`:

```text
$TTL 300
@   IN SOA ns1.example.com. hostmaster.example.com. (
        2026102401 ; serial
        3600       ; refresh
        900        ; retry
        604800     ; expire
        300 )      ; minimum
    IN NS ns1.example.com.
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
  -v "$PWD/dns/zones/example.com.zone:/etc/bind/zones/example.com.zone:ro" \
  internetsystemsconsortium/bind9:9.20
```

Port 5353 avoids conflicts with a resolver already listening on port 53. Check that the zone loads:

```sh
docker exec owner-dns dig @127.0.0.1 example.com SOA +short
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

An **infrastructure** (infra) groups providers, block templates, and scopes under one owner team. It also defines
how Infrabuf runs Terraform. This infra will manage application DNS records.

Open **Home → Provide**, then choose **Create Infra**.

| Setting | Value |
| --- | --- |
| Owning team | `platform` |
| Name | `dns` |
| Description | `Authoritative DNS for application records` |
| Type | `Terraform` |
| Executable | The absolute Terraform path from installation, such as `/usr/local/bin/terraform`. |
| Deduplicator length | `3`. |

## Configure the DNS provider

A **provider type** identifies a Terraform plugin and its version. A **provider** configures that plugin with the
endpoint and credentials to use. Here, both describe how to connect to the DNS server.

Open the infrastructure's **Provider Types** tab and choose **Create Provider Type**.

| Setting | Value |
| --- | --- |
| Name | `dns` |
| Link | `hashicorp/dns` |
| Version | `3.6.2` |
| Secret overrides | `/update/*/key_secret` |

The `*` matches each `update` entry, so Infrabuf treats its `key_secret` as a secret and masks it in responses.

Creating the type starts a schema synchronization **job**, a background task with a status and logs. Wait for it to
complete. If it fails, open the linked job, check its logs, correct the executable or network issue, then choose
**Sync schema** on the provider type's page.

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

A **data source** stores the files used by templates. A Local source stores files directly in Infrabuf; here it will
hold a Terraform module (reusable code for creating a DNS record) and its JavaScript validator.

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

variable "fqdn" {
  type = string
}

variable "addresses" {
  type = list(string)
}

resource "dns_a_record_set" "record" {
  zone      = "example.com."
  name      = trimsuffix(var.fqdn, ".example.com")
  addresses = var.addresses
  ttl       = 300
}
```

The module fixes the zone to `example.com.` and removes `.example.com` from the supplied FQDN to get the record name.
The template below restricts FQDNs to a single label under `example.com`, such as `checkout.example.com`.

Choose **Create file** again. Set **Path** to `validators/dns-name.js` and paste this into **Initial contents**:

```javascript
function validate(block, context) {
  var answer = context.client.get("/api/infras/" + block.infra.iD + "/blocks", {
    values__fqdn: block.values.fqdn,
    size: 2
  });
  if (!answer.ok) {
    return "Cannot check DNS name availability: " + answer.data.detail;
  }
  var taken = answer.data.items.some(function (other) {
    return other.iD !== block.iD;
  });
  if (taken) {
    return "This FQDN is already used in this infrastructure";
  }
}
```

The validator searches all scopes in this infrastructure for the same `fqdn`. Omitting a `scope` filter makes the
check span the whole infra. It skips the block being saved, so editing a block does not conflict with itself.
It checks saved blocks only: it cannot see records created by hand, and concurrent saves can both pass the check.

## Create the block template

A **block template** connects a module to the form consumers fill in and the validation rules for those inputs.
Consumers can create DNS records from this template without writing Terraform.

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
| `fqdn` | String | Required | `FQDN` | Set the regular expression below. |
| `addresses` | Array | Required | `IPv4 addresses` | Item type: String; set the item regular expression below. |

The field names match the module's two variables. Set **Regular expression** for `fqdn` to:

```text
^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.example\.com$
```

This accepts third-level names such as `checkout.example.com`, but rejects `example.com`,
`checkout.apps.example.com`, and names in other domains. Lowercase input keeps comparisons consistent.

For `addresses`, set the String item's **Regular expression** to:

```text
^[0-9]{1,3}(\.[0-9]{1,3}){3}$
```

This checks each array item for four dot-separated numbers. It is a simple IPv4 format check; it does not enforce
that each number is at most 255.

## Create and grant a scope

A **scope** is a workspace for blocks, with its own Terraform state tracking the resources it manages. Granting it
to a team lets that team manage its blocks and apply changes, while the infra owner controls shared configuration.

Open the infrastructure's **Scopes** tab and choose **Create Scope**.

| Setting | Value |
| --- | --- |
| Name | `apps` |
| Deduplicator | `app` |
| Granted to team | `app` |
| Default provider | `dns-main` |

The default provider supplies the `dns` provider to the module, so the form has no provider field.

Members of `app` can now manage blocks and run diff/apply in this scope. The `platform` team keeps ownership of the
infrastructure, provider, template, and scope configuration.

## Create a block

A **block** is one configured instance of a template. Here, it describes one DNS name and its IPv4 addresses.

Open **Home → Consume** and choose `apps` under `dns`. If you created a separate consumer account, sign in with it now.

On the scope's **Blocks** page, choose **Add Block**:

- **Name:** `checkout`.
- **Block Template:** `dns_record`.
- **FQDN:** `checkout.example.com`.
- **IPv4 addresses:** `10.20.0.5`, then choose **Add item** and enter `10.20.0.6`.

Save the block. Its stored name is `checkout`.

Next, add a second block named `checkout-legacy` with **FQDN** `checkout.example.com`. Saving it fails with
"This FQDN is already used in this infrastructure". The same check applies to blocks in any other scope of this infra.

A new block has status **New**. Saving it records the intended configuration. It does not create a DNS record.

## Review the diff

A **diff** is a Terraform plan showing how the saved blocks would change the actual DNS server.
Choose **Diff & apply** with no blocks selected to calculate a diff for the entire scope. Wait for the job to finish.

The plan should propose one record: `module.checkout.dns_a_record_set.record` with name `checkout`, zone
`example.com.`, and both addresses. The summary should read `Plan: 1 to add`. Check that the plan contains only
this creation.

## Apply the reviewed changes

An **apply** executes the reviewed changes against the real infrastructure. Type `apply` into the confirmation field,
then choose **Apply plan**. Wait for the job to complete successfully.

Infrabuf calculates a fresh plan before applying and checks that it matches the reviewed changes. If it reports that
infrastructure changed since the diff was calculated, choose **Calculate a new diff**, review the new plan, and
confirm again.

After a successful apply, the block's status becomes **Applied**. Confirm the record on the DNS server:

```sh
docker exec owner-dns dig @127.0.0.1 checkout.example.com A +short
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

- [Core concepts and entity relationships]({{< relref "concepts.md" >}}) — understand the objects you just created.
- [Preparing infrastructure](../../preparing-infrastructure/) — build reusable templates.
- [Using infrastructure](../../using-infrastructure/) — learn block workflows, filters, and jobs.
- [Block validation](../../advanced/block-validation/) — learn the validator's rules and client API.
- [Advanced topics](../../advanced/) — explore deeper references.
- [Administration](../../administration/) — manage users, teams, and settings.

[dns-provider]: https://registry.terraform.io/providers/hashicorp/dns/3.6.2/docs
