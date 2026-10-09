---
title: "Quick start: your first infrastructure change"
weight: 2
---

# Quick start: your first infrastructure change

This walkthrough starts with an empty Infrabuf instance. You will prepare an infrastructure as its owner, grant a scope
to a consumer team, and use a form to provision, review, and apply a block.

The example uses HashiCorp's [Random provider][random-pet] to generate a name. It needs no cloud account or
credentials and makes no changes to external infrastructure.
You will still use the same provider, module, form, diff, and apply workflow used for real infrastructure.

## Before you start

You need:

- A running Infrabuf instance and a superuser account for the initial setup.
- Terraform installed at a known absolute path on the worker machine.
- Worker access to the Terraform provider registry to download `hashicorp/random` version `3.6.3`.

See [Installation]({{< relref "installation.md" >}}) if you need an instance.

## Create the owner and consumer teams

Sign in as the superuser and open **Teams** in the administration navigation.

1. Choose **Create team**. Set **Short name** to `platform` and **Full name** to `Platform team`.
   Enable **Allow creating infra**, then create the team.
2. Open the team's detail page and use **Add member** to add your account.
3. Create another team with **Short name** `app` and **Full name** `Application team`.
   Leave **Allow creating infra** disabled for this team.
4. Add your account to `app` too, so the consumer scope appears in your home view.

For this walkthrough, one account acts as both owner and consumer. In a shared instance, these are normally different
teams and accounts. A superuser bypasses team permission checks; to try the actual consumer restrictions, create a
regular user in **Users**, add it only to `app`, and sign in as that user after preparing the scope.

## Create an infrastructure

Open **Home → Provide**, then choose **Create Infra**.

| Setting | Value |
| --- | --- |
| Owning team | `platform` |
| Name | `Getting started` |
| Description | `First self-service infrastructure` |
| Type | `Terraform` |
| Executable | The absolute Terraform path from installation, such as `/usr/local/bin/terraform`. |
| Deduplication | Prefix, length `3`. |

Create the infrastructure. Its overview includes a setup checklist and links to provider types, providers, block
templates, and scopes.

## Configure a provider

Open the infrastructure's **Provider Types** tab and choose **Create Provider Type**.

| Setting | Value |
| --- | --- |
| Name | `random` |
| Source | `hashicorp/random` |
| Version | `3.6.3` |
| Secret overrides | Leave empty. |

Creation starts a schema synchronization job automatically. Wait for it to complete before continuing.
If it fails, open the linked job, check its logs, correct the executable or network issue, then choose **Sync schema**
on the provider type's detail page.

Open the infrastructure's **Providers** tab and create a provider:

- **Name:** `random-main`.
- **Provider type:** `random`.
- **Provider values:** leave the configuration empty; this provider needs no credentials or connection settings.

## Add a module to a data source

Open **Data Sources** and choose **Create data source**:

- **Owning team:** `platform`.
- **Name:** `quick-start-modules`.
- **Type:** `Local`.

A local data source stores files in Infrabuf and lets you create and edit them in the UI. You do not need to create a
folder on the worker's filesystem.

Open the source and choose **Create file**. Use `modules/pet/main.tf` as the **Path**, and paste this into
**Initial contents**:

```hcl
terraform {
  required_providers {
    random = {
      source  = "hashicorp/random"
      version = "3.6.3"
    }
  }
}

variable "prefix" {
  type = string
}

resource "random_pet" "example" {
  prefix = var.prefix
  length = 2
}

output "name" {
  value = random_pet.example.id
}
```

Create the file. The module accepts one input, `prefix`, and manages one generated name.
Its output is available for more advanced modules to reference later.

## Turn the module into a block template

Return to the infrastructure's **Block Templates** tab and choose **Create Block Template**.

| Setting | Value |
| --- | --- |
| Name | `generated_name` |
| IaC data source | `quick-start-modules` |
| Module directory | `modules/pet` |
| Use JavaScript validator | Leave disabled. |

Under **Form fields**, choose **Add field** and configure:

| Setting | Value |
| --- | --- |
| Name | `prefix` |
| Type | `String` |
| Mode | `Required` |
| Verbose name | `Name prefix` |

Leave the other field settings empty and create the template.
The field's **Name** matches the module variable `prefix`; the display name is the label consumers see on the form.
The **Module directory** points to the containing directory, rather than to `main.tf` itself.

## Create and grant a scope

Open the infrastructure's **Scopes** tab and choose **Create Scope**.

| Setting | Value |
| --- | --- |
| Name | `sandbox` |
| Deduplicator | `app` |
| Granted to team | `app` |
| Default provider | `random-main` |

Create the scope. Its deduplicator is three characters long, matching the infrastructure's configured length.
The default provider lets this simple template use `random-main` without adding a provider selector to its form.

Members of `app` can now manage blocks and run diff/apply in this scope. The `platform` team retains ownership of the
infrastructure, providers, templates, and scope configuration.

## Create a block

Open **Home → Consume** and choose `sandbox` under `Getting started`.
If you created a separate consumer account, sign in with it now.

On the scope's **Blocks** page, choose **Add Block**:

- **Name:** `demo`.
- **Block Template:** `generated_name`.
- **Name prefix:** `demo`.

Save the block. With the configured scope prefix, its stored name is `appdemo`.
The block name identifies the module instance; **Name prefix** is a separate value passed to the module.

The block starts with status **New**. Saving it records the intended configuration in Infrabuf.
The generated resource is created only when you apply a reviewed diff.

## Review the diff

Choose **Diff & apply** with no blocks selected to calculate a diff for the entire scope.
Wait for the background job to finish.

The plan should propose creating one `random_pet` resource under the `appdemo` module. The generated name is unknown
until apply, so an output marked “known after apply” is expected.

Check that the plan contains the creation you intended and no unexpected changes. In real infrastructure, this is where
you inspect proposed modifications, replacements, and deletions before proceeding.

## Apply the reviewed changes

Type `apply` into the confirmation field, then choose **Apply plan**. Wait for the job to complete successfully.

Infrabuf calculates a fresh plan before applying and checks that it matches the reviewed changes.
If it reports that infrastructure changed since the diff was calculated, choose **Calculate a new diff**, review the
new plan, and confirm again.

After a successful apply, the dialog shows **APPLIED** and the block's status becomes **Applied**.
Run **Diff & apply** again: the scope should have no pending changes, and there should be nothing to apply.

## Make another change

Edit the block and change **Name prefix** from `demo` to `example`. Save it.
The block becomes **Changed**. Calculate a new diff, review the proposed replacement, and apply it.

This is the normal consumer loop: **provision → diff → apply**. Provisioning creates or updates the intended block
configuration; applying changes the managed resources.

## What to read next

Read [Core concepts and entity relationships]({{< relref "concepts.md" >}}) to understand the objects you just created.
Continue with [Preparing infrastructure](../../preparing-infrastructure/) to build reusable templates, or
[Using infrastructure](../../using-infrastructure/) for block workflows, filters, and jobs.
[Advanced topics](../../advanced/) and [Administration](../../administration/) provide the deeper references.

[random-pet]: https://registry.terraform.io/providers/hashicorp/random/3.6.3/docs/resources/pet
