# To-do list

* block forms - references to block type and provider type show their ids instead of names
* block create form - name and block template fields should have more space between them
* block field and provider field should have a default value
* secrets inside block/provider values - on update we must compare values with no secrets. otherwise user can type exactly the same secret value as it already was and get validation error. this reveals current value of a secret

* infra owner should have an option to adjust the state (terraform state commands)

* advanced value filters - ge, le, contains, nested filtering for objects and arrays
* block filter should limit the scope of the diff-apply. the button should outline it.
* form fields: number field should have `integer: bool` param
* Block secrets still can be exposed through state and diff - it has to be addressed in a way 
* check out SQL queries for checking permissions. Perhaps some indices are required.
* auth hardening. Auth needs csrf protection; Password change does not revoke existing sessions
* Datafile validation should prevent creating a file with path which includes another file implying it's a folder
    E.g. /dir/abc - this is an existing file. /dir/abc/f.txt - we try to create this.
* Destroy some or all blocks, add destroy button

## Big features
* invalidation of stored block values. Block values may become invalid after they are already saved, e.g. template has changed or dependent block has changed.
* introduce different modes of applying changes: self-apply mode (consumers apply by themselves), approve mode, and
  owner-apply mode:
    * self-apply: consumers apply on their own
    * approve mode: the changes must be pre-approved by infra owner. After they are approved, the consumer is able to
      apply them.
    * owner-only mode: the consumers just create the requests for change, then these requests are applied (or not) by
      owners only


## Open questions
* Is there an option to specify a list of allowed providers in a block template? - no, need to add


## Refactoring
* QueryOption uses field names as strings which is not quite accurate. We already have string constants for every field, we should use them instead of just strings.
