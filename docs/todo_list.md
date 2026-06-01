# To-do list


* Introduce secrets
* Introduce swagger
* Adjust delete routes for provider, provider type, block template and block. Deletion should also extract all dynamic realtions and delete all dependent blocks/block templates.
* Introduce "delete preview" GET route for each entity to display the full set of objects supposed for deletion
* check out SQL queries for checking permissions. Perhaps some indices are required.
* check escaping of special symbols in "like" api filters
* Update queries - add list of the fields to update effectively updating only the fields that were specified in PATCH
* make api client available for the validator code so custom validation can refer any entity existing in the system (according to its permissions)
* adjust block and block template validation. make sure they cannot refer to the entities outside their scope, e.g. blocks in another tenant or providers in another infra.
* make sure no circular dependencies exist in dynamic relations
