# IaCinator

## What it is

Web app for low-code network (primary focus) and infrastructure automation. The app divides its users into two main roles - infra owners and infra customers. Infra owners provide IaC templates (terraform modules) + custom validation. For customers this looks like web forms + infra inventory.

Customer is able to:
1. View available infra tenants (pieces of insfrastructure granted to customers)
2. List blocks (resources) and their properties in an infra tenant.
3. Add/edit/delete blocks via web forms.
4. View diff between the intended state (the blocks provisioned by the user) and the real state of the infra
6. View status per each block (new/changed/applied/deleted)
7. Apply the changes (all at once or individually)


Owner is able to:
1. Set up new templates, providers, infrastructures.
2. Create infra tenants and grant permissions to customers.
3. Deliver available providers ("drivers" which interact with the real infra)
4. Define web forms, validation, and IaC implementation - all of this is bound to templates.
5. Act as a customer for their own infra


## Intended Audience

Mostly - IT stuff of middle-to-large companies, mostly infra-related (Network engineers, SREs, DevOps, System administrators). This tool helps to create intra-company self-service portal where one team/department can safely share the change management of their infra with other teams/departments.

## What it is not

* IaCinator automates change management. All other types of automation are out of scope.
* Iacinator does not host or execute custom scripts
* Iacinator works with infrastructure only (network, cloud, VMs and so on), generic business process automation is out of scope


## Implementation stages

1. Make iac management (terraform module based) + forms + validation
2. Add permissions
3. sensitive data mgmt
4. Add multitenancy
5. Add branching support (netbox like)
6. Add terraform support


## Permission model
Infra owners can create/modify infra tenants and grant permissions to these tenants to groups of users.
Infra tenant is a "piece" of infra. Access to this piece can be granted to certain group of customers.
Infra tenant can be shared or private - it impacts RO visibility of the tenant.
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
- locked_by_job_id (fk -> Job, nullable)  # set while schema sync is scheduled or running
- infra (fk -> Infra)


Provider
- id
- name
- type (fk -> ProviderType)
- values (Json)


Infra
- id
- name
- description
- Team (fk -> Team)
- type  # Terraform/Pulumi
- dedup_is_suffix  # prefix/suffix switch for all tenants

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


InfraTenant
- id
- name
- infra (fk -> Infra)
- deduplicator  # prefix/suffix for resource names to avoid name collisions
- granted_to (fk -> Team, nullable)  # null means tenant is granted to no one and is managed by the infra owner
- default_provider (fk -> Provider, nullable)  # optional provider used by default for tenant blocks
- state
- locked_by_job_id (fk -> Job, nullable)  # active calc_diff / apply job

Block
- id
- name
- tenant (fk -> InfraTenant)
- template (fk -> BlockTemplate)
- values (Json)
- requires_validation (bool)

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
- locked_by_job_id (fk -> Job, nullable)  # active datasource_sync job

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
- started_by_user_id (fk -> User)
- started_at / finished_at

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
