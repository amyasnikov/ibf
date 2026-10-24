---
title: "Core concepts and entity relationships"
weight: 3
---

# Core concepts and entity relationships

Infrabuf separates preparing infrastructure from using it. Owners define the available modules, providers, forms, and
rules. Consumers configure blocks inside scopes granted to their teams.

## The ownership hierarchy

{{< figure src="../../../images/entity-relationships.svg" alt="Nested ownership hierarchy and entity references" >}}

The diagram shows a team owning data sources and an infrastructure. Inside the infrastructure are provider types,
providers, block templates, and scopes; each scope contains its blocks. Solid rectangles indicate containment.
Dashed arrows indicate references or access grants, rather than ownership.

An owner team can own several infrastructures and data sources. An infrastructure can contain several scopes;
its providers and templates are shared infrastructure definitions, rather than children of a particular scope.
A consumer team receives access to a scope while the infrastructure remains owned by its original team.

## Main entities

| Entity | Purpose | Belongs to |
| --- | --- | --- |
| Team | Groups users and owns infrastructure definitions and data sources. | The Infrabuf instance. |
| Data source | Supplies module and validator files, stored locally or synchronized from Git. | An owner team. |
| Infrastructure (infra) | Groups infrastructure definitions and execution settings. | An owner team. |
| Provider type | Defines a provider's source, version, and configuration schema. | An infrastructure. |
| Provider | Holds a configured instance of a provider type. | An infrastructure. |
| Block template | Connects a module to its form fields and optional JavaScript validator. | An infrastructure. |
| Scope | Holds blocks and IaC state, and can be granted to a consumer team. | An infrastructure. |
| Block | Records one instance of a template and the values supplied for it. | A scope. |

### Teams and users

A user can belong to several teams. Team membership determines whether the user acts as an infrastructure owner or a
scope consumer. These roles are relative to the infrastructure being accessed: the same user can own one infrastructure
and consume another.

An administrator with superuser access manages users and teams. Teams need **Allow creating infra** enabled for regular
members to create infrastructures. Superusers bypass that restriction.

### Data sources and files

A **local** data source stores files directly in Infrabuf. Owners create and edit these files through the application.
“Local” does not mean a directory on an owner's laptop or a shared directory on the worker.

A **Git** data source brings files from a configured repository and branch into Infrabuf through synchronization jobs.
Its synchronized files supply the module or validator code used by a template.

A data source is owned by a team and can supply several templates. A template selects a module directory within its
IaC data source and, if validation is enabled, a validator file that can come from another data source.

### Infrastructures

An **infrastructure**, called an **infra** in the UI, groups a team's providers, templates, and scopes.
It defines the IaC type and the executable that workers use to run its jobs. The currently implemented type is
**Terraform**.

An infrastructure also defines whether scope deduplicators are added as a prefix or suffix, and their required length.
These distinguish block names between scopes. They do not automatically rewrite every resource name inside a module;
module authors still control how module inputs are used in actual infrastructure names.

### Provider types and providers

A **provider type** identifies the IaC provider implementation, such as `hashicorp/random` at a particular version.
Its schema is obtained by a background job and describes the configuration accepted by provider instances.

A **provider** is a configured instance of that type. A real infrastructure might have multiple providers of the same
type for different accounts or endpoints. The DNS provider used in the quick start needs the address and TSIG key of
the DNS server it updates.

A scope may specify a default provider. Templates can also define provider fields to let a block select provider
instances explicitly, including different aliases for a module that uses multiple providers.

### Block templates and modules

A **block template** is the item on the self-service menu. It brings together:

- An IaC module, selected by data source and directory.
- Form fields that describe the accepted input values.
- Optional JavaScript validation for rules that need more than individual field constraints.

The module contains the implementation. The form is the consumer-facing interface to that implementation.
For Terraform, ordinary form field names match module input variables. Provider fields instead configure module
provider bindings, and block fields pass references to other modules' outputs.

A template is shared by blocks across the infrastructure's scopes. Consumers choose a template and supply its inputs;
they do not need to write the underlying module.

### Scopes

A **scope** is the workspace in which consumers manage blocks. It belongs to one infrastructure, has its own IaC state,
and can be granted to one consumer team. If it is granted to no team, the infrastructure owner manages it.

Granting a scope lets the consumer team work with its blocks and run diff/apply. It does not transfer ownership of the
infrastructure or give that team permission to edit shared templates and providers.

The scope's deduplicator is added to block names using the infrastructure's prefix/suffix setting.
For example, the quick start's `app` prefix turns a block named `checkout` into `appcheckout`.

### Blocks

A **block** is an instance of a template inside a scope. It has a name and values entered through the template's form.
One block corresponds to a module instance, which may manage one resource or many related resources.

For example, a “Virtual machine” template could expose CPU, memory, and network fields while its module manages a VM,
a disk, and a network attachment together.

Blocks can reference providers and other blocks through relation fields. Block references select outputs defined by the
referenced block's module. Referenced blocks must belong to the same scope; dependency cycles are rejected.

## References between entities

Containment tells you where an entity lives. References tell you what it uses:

- A provider uses a provider type from the same infrastructure.
- A template uses module files and optional validator files from data sources.
- A block uses a template from its scope's infrastructure.
- A scope's default provider and a block's selected providers come from that infrastructure.
- A block can use another block's module outputs within the same scope.
- A scope can be granted to a team different from its infrastructure's owner.

These relationships also affect deletion. An entity that is still required by another entity may be blocked from
deletion. Review the deletion dialog for dependencies and any related objects that would also be removed.

## Intended configuration, real resources, and state

The saved blocks describe the **intended configuration**. Creating or editing a block updates that configuration.
It does not immediately change the real infrastructure.

A **diff** runs an IaC plan to compare the intended configuration with the managed infrastructure.
An **apply** runs the reviewed changes. Infrabuf replans before applying and refuses the apply if the meaningful changes
no longer match the reviewed plan.

The scope's **IaC state** records the resources managed by that scope. Infrabuf stores this state for subsequent jobs.
State tracks managed resources; saved blocks define what you want.

| Block status | Meaning |
| --- | --- |
| New | New block not yet reconciled to a clean plan. |
| Changed | The block has pending changes. |
| Applied | The latest reconciliation recorded no pending changes. |

A recorded status is not a continuous check of external infrastructure. Calculate a new diff when you need to see the
current proposed changes. A diff can mark a block Applied when it finds no changes, even without an apply job.

## Jobs and filters

**Jobs** run background work such as Git synchronization, provider schema synchronization, diff calculation, and apply.
Each job has a status and logs. Watch the job to distinguish a saved configuration from completed infrastructure work.
A running job can lock the affected entity to prevent conflicting operations.

**Custom filters** narrow the scope's block list by templates and field values. **Saved filters** keep a named view for
reuse. Filters organize what you see; they do not grant access or change block configuration.
When applying selected blocks, review the plan: IaC dependencies can affect the work included in a targeted plan.

## Example: an infrastructure buffet

The `platform` team runs the authoritative DNS server. It prepares an infrastructure with a DNS provider, a data
source holding a module and a validator, and a `dns_record` template. It creates an `apps` scope and grants it to the
`app` team.

The `app` team enters a DNS name and its IPv4 addresses, then saves a block. The validator rejects a name that another
block in the scope already uses. A diff shows the record the DNS server will receive. Once a consumer applies the
reviewed plan, the record exists on the server and is recorded in the scope's state.
The platform team maintains the menu; the application team serves itself within the granted scope.

Follow the [Quick start]({{< relref "quick-start.md" >}}) to build this example.
