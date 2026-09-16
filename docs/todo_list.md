# To-do list


* check out SQL queries for checking permissions. Perhaps some indices are required.
* auth hardening. Auth needs csrf protection; Password change does not revoke existing sessions
* Superuser creation via CLI must show error text if something goes wrong
* Datafile validation should prevent creating a file with path which includes another file implying it's a folder
    E.g. /dir/abc - this is an existing file. /dir/abc/f.txt - we try to create this.
* Destroy some or all blocks, add destroy button

## Big features

* introduce different modes of applying changes: self-apply mode (consumers apply by themselves), approve mode, and
  owner-apply mode:
    * self-apply: consumers apply on their own
    * approve mode: the changes must be pre-approved by infra owner. After they are approved, the consumer is able to
      apply them.
    * owner-only mode: the consumers just create the requests for change, then these requests are applied (or not) by
      owners only
* Query filters for blocks based on any field in a block template. Useful example - switch port configurator. User wants to see all ports for a specific server/switch.


## Frontend findings
* yaml/json editor (like in provider values) - clicking on an empty string where the main text is finished does not bring focus to the edit box.


## Open questions
* Is there an option to specify a list of allowed providers in a block template? - no, need to add


## Refactoring
* QueryOption uses field names as strings which is not quite accurate. We already have string constants for every field, we should use them instead of just strings.
