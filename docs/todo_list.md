# To-do list


* Introduce secrets
* Introduce swagger
* check out SQL queries for checking permissions. Perhaps some indices are required.
* Update queries - add list of the fields to update effectively updating only the fields that were specified in PATCH


## Big features

* introduce different modes of applying changes: self-apply mode (grantees apply by themselves), approve mode, and owner-apply mode:
    * self-apply: grantees apply on their own
    * approve mode: the changes must be pre-approved by infra owner. After they are approved, the grantee is able to apply them.
    * owner-only mode: the grantees just create the requests for change, then these requests are applied (or not) by owners only
* Query filters for blocks based on any field in a block template. Useful example - switch port configurator. User wants to see all ports for a specific server/switch.