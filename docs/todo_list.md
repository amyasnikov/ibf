# To-do list


* Get rid of is_used mark. Use normal db relations **without cascasde** to detect files that should not be touched. This applies to validator files only, does not apply to tf files.
* Introduce secrets
* Introduce "delete preview" GET route for each entity to display the full set of objects supposed for deletion
* check out SQL queries for checking permissions. Perhaps some indices are required.
* check escaping of special symbols in "like" api filters
* Update queries - add list of the fields to update effectively updating only the fields that were specified in PATCH
