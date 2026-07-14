# To-do list


* Introduce secrets
* check out SQL queries for checking permissions. Perhaps some indices are required.
* auth hardening. Auth needs csrf protection; Password change does not revoke existing sessions
* Superuser creation via CLI must show error text is something goes wrong
* Datafile validation should prevent creating a file with path which includes another file implying it's a folder
    E.g. /dir/abc - this is an existing file. /dir/abc/f.txt - we try to create this.
* Destroy some or all blocks, add destroy button


## Big features

* introduce different modes of applying changes: self-apply mode (grantees apply by themselves), approve mode, and owner-apply mode:
    * self-apply: grantees apply on their own
    * approve mode: the changes must be pre-approved by infra owner. After they are approved, the grantee is able to apply them.
    * owner-only mode: the grantees just create the requests for change, then these requests are applied (or not) by owners only
* Query filters for blocks based on any field in a block template. Useful example - switch port configurator. User wants to see all ports for a specific server/switch.


## Frontend findings
* Team short name constraints should be loosen to both case letters, numbers and underscores
* Infra creation - "use suffix deduplication" - weird + infra name and team name should be flipped
* provider type schema sync - only "providers" makes sense, resources take too much space and no sense in the app
* yaml/json editor (like in provider values) - clicking on an empty string where the main text is finished does not bring focus to the edit box.
* provider values - very inconvenient to fill, has to open provider schema in a new tab
* http://127.0.0.1:5173/infras/1/providers -  UI path shows *Infras > mikrotik* which is weird, mikrotik is a provider type. Moreover, this label does not change if I switch the tab (to resource blocks for instance)
* tenant creation - UI should hint about deduplicator length and suffix/prefix
* When tenant is created UI is switched to tenant detail view which is outside of infra. This is inconvenient, a user likely want to proceed with infra provisioning.

* Tenant detail view - infra link should be more visible
* Blocks list under a tenant. Resource Template is not clickable, must be a link.
* Caustomer should be able to see data files of a block template

* Resource Template detail view. Data source is not a link as well. Plus local path should be a link to files list with a prefix equal to that path
* Diff and apply UX is weeeeeird. When waiting for a new diff the old one should disappear, it looks confusing.
* Apply is super silent + does not update the diff. It should be something like a spinner and "APPLIED" inscription when the jobs gets completed. The diff must be updated as well.
* when a Job is in progress a spinner should appear instead of diff
* Diff and apply buttons are duplicated - there is no sense in it.


## Open questions
* Is there an option to specify a list of allowed providers in a block template?