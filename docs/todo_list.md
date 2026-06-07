# To-do list


* Introduce secrets
* Introduce swagger
* Adjust delete routes for provider, provider type, block template and block. Deletion should also extract all dynamic realtions and delete all dependent blocks/block templates.
* Introduce "delete preview" GET route for each entity to display the full set of objects supposed for deletion
* check out SQL queries for checking permissions. Perhaps some indices are required.
* Update queries - add list of the fields to update effectively updating only the fields that were specified in PATCH


## Big features

* introduce different modes of applying changes: self-apply mode (grantees apply by themselves), approve mode, and owner-apply mode:
    * self-apply: grantees apply on their own
    * approve mode: the changes must be pre-approved by infra owner. After they are approved, the grantee is able to apply them.
    * owner-only mode: the grantees just reate the requests for change, then these requests are applied (or not) by owners only
