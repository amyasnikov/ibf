---
title: "Preparing infrastructure for consumers"
weight: 2
bookCollapseSection: true
---

# Preparing infrastructure for consumers

Infrastructure owners turn Terraform modules into forms that other teams can use. Prepare the shared objects first,
then grant a scope to a consumer team. Owners can also provision and apply blocks themselves.

1. [Create an infrastructure](infrastructures/) and choose the worker's Terraform or OpenTofu executable.
2. [Prepare a data source](data-sources/) containing modules and, optionally, JavaScript validators.
3. [Configure provider types and providers](providers/) for the services the modules manage.
4. [Create scopes](scopes/) to separate Terraform state and grant access.
5. [Create block templates](block-templates/) and [define their form fields](form-fields/).

For a complete example, follow the [quick start](../getting-started/quick-start/). See the
[permission model](../advanced/permissions/) for the difference between owner and consumer access.
