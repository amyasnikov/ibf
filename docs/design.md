# Infrabuf

## What it is

Web app for low-code network (primary focus) and infrastructure automation. The app divides its users into two main
roles - infra owners and infra consumers. Infra owners provide IaC templates (terraform modules) + custom validation.
For consumers this looks like web forms + infra inventory.

Consumer is able to:
1. View available infra scopes (pieces of insfrastructure granted to consumers)
2. List blocks (resources) and their properties in an infra scope.
3. Add/edit/delete blocks via web forms.
4. View diff between the intended state (the blocks provisioned by the user) and the real state of the infra
6. View status per each block (new/changed/applied)
7. Apply the changes (all at once or individually)


Owner is able to:
1. Set up new templates, providers, infrastructures.
2. Create infra scopes and grant permissions to consumers.
3. Deliver available providers ("drivers" which interact with the real infra)
4. Define web forms, validation, and IaC implementation - all of this is bound to templates.
5. Act as a consumer for their own infra


## Intended Audience

Mostly - IT stuff of middle-to-large companies, mostly infra-related (Network engineers, SREs, DevOps, System
administrators). This tool helps to create intra-company self-service portal where one team/department can safely share
the change management of their infra with other teams/departments.

## What it is not

* Infrabuf automates change management. All other types of automation are out of scope.
* Iacinator does not host or execute custom scripts
* Iacinator works with infrastructure only (network, cloud, VMs and so on), generic business process automation is out
  of scope


## Implementation stages

1. Make iac management (terraform module based) + forms + validation
2. Add permissions
3. sensitive data mgmt
4. Add multitenancy
5. Add branching support (netbox like)
6. Add terraform support


## Permission model
Infra owners can create/modify infra scopes and grant permissions to these scopes to groups of users.
Infra scope is a "piece" of infra. Access to this piece can be granted to certain group of consumers.
Infra scope can be shared or private - it impacts RO visibility of the scope.
Group owner can manage its group and add/delete users.


## Data model

User
- id
- username
- email
- password_hash
- is_superuser


Team
- id
- short_name
- full_name

TeamUsers
- user (fk -> User)
- team (fk -> Team)

Session
- id
- user (fk -> User)
- expires_at


ProviderType
- id
- name  # regex: [a-z][a-z0-9-]*
- link  # Terraform required_providers.source, immutable after create
- version  # SemVer-like, mutable after create
- schema (Json)  # read only, filled internally after provider install + schema extraction
- locked_by_job_id (fk -> Job, nullable)  # set while a schema sync job owns the provider type; see ADR 0001
- infra (fk -> Infra)


Provider
- id
- name  # immutable: it is the provider alias recorded in IaC state
- type (fk -> ProviderType)  # immutable; a provider type with providers cannot be deleted
- values (Json)


Infra
- id
- name
- description
- Team (fk -> Team)
- type  # Terraform/Pulumi
- dedup_length  # exact length required for all scope deduplicators

BlockTemplate
- id
- name
- form_fields  # Json array of objects
- validator_type
- validator_data_source (fk -> DataSource)
- validator_path
- validator_context (json)
- iac_data_source (fk -> DataSource)
- iac_path   # local relative path to a folder inside data_source; "." selects the data source root
- infra (fk -> Infra)


InfraScope
- id
- name
- infra (fk -> Infra)
- deduplicator  # unique within infra; exactly infra.dedup_length characters
- granted_to (fk -> Team, nullable)  # null means scope is granted to no one and is managed by the infra owner
- default_provider (fk -> Provider, nullable)  # optional provider used by default for scope blocks
- state
- state_providers (m2m -> Provider)  # providers recorded in state; see below

Terraform needs a configuration for every provider recorded in the scope state, including providers that no block
uses anymore (e.g. after the last block using a provider is deleted, its resources are destroyed by the next apply).
`state_providers` is recomputed from the state after every plan, apply and import and those providers are always
rendered into the configuration. Before apply and import, the providers the scope configuration uses are added to the
set, so they cannot be deleted while the job creates resources with them. A provider in the set cannot be deleted
(enforced by a foreign key); once its last resource is destroyed it leaves the set.

Block
- id
- name
- scope (fk -> InfraScope)
- template (fk -> BlockTemplate)
- values (Json)

this model is required for one purpose - to track dependencies when an object is gonna be deleted

DynamicRelation
- id
- type  # block-block, block-provider, blocktemplate-blocktemplate, blocktemplate-providertype
- requestor_id
- dependency_id


DataSource
- id
- name
- type (local/git)
- type_values (Json)
- include_patterns
- team (fk -> Team)

DataFile
- id
- data_source (fk -> DataSource)
- path
- data
- checksum


Job
- id
- workflow
- arguments (Json)
- logs
- status

## architecture

- web backend - golang
- background worker - golang
- database - postgres
- task queue - postgres
- frontend - SPA (react)


## Libraries used (go)

Webserver - Gin
DB - pure SQL (pgx, repository + uow patterns)
migrations - Goose
task queue - river
iac tool - opentofu
validation code - goja


## Code guidelines
* Use clean architecture + DDD.
