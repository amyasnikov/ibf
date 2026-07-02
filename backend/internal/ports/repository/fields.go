package repository

type UserField string
type TeamField string
type DataFileField string
type DataSourceField string
type ProviderTypeField string
type ProviderField string
type InfraField string
type InfraTenantField string
type BlockTemplateField string
type BlockField string

var (
	UserFieldEmail       UserField = "email"
	UserFieldPassword    UserField = "password_hash"
	UserFieldIsSuperuser UserField = "is_superuser"

	TeamFieldShortName TeamField = "short_name"
	TeamFieldFullName  TeamField = "full_name"

	DataFileFieldPath     DataFileField = "path"
	DataFileFieldData     DataFileField = "data"
	DataFileFieldChecksum DataFileField = "checksum"

	DataSourceFieldName       DataSourceField = "name"
	DataSourceFieldTypeValues DataSourceField = "type_values"

	ProviderTypeFieldVersion         ProviderTypeField = "version"
	ProviderTypeFieldSchema          ProviderTypeField = "schema"
	ProviderTypeFieldSchemaIsSyncing ProviderTypeField = "schema_is_syncing"

	ProviderFieldName   ProviderField = "name"
	ProviderFieldValues ProviderField = "values"

	InfraFieldTeamID        InfraField = "team_id"
	InfraFieldName          InfraField = "name"
	InfraFieldDescription   InfraField = "description"
	InfraFieldExecutable    InfraField = "executable"
	InfraFieldType          InfraField = "type"
	InfraFieldDedupIsSuffix InfraField = "dedup_is_suffix"
	InfraFieldDedupLength   InfraField = "dedup_length"

	InfraTenantFieldName            InfraTenantField = "name"
	InfraTenantFieldDeduplicator    InfraTenantField = "deduplicator"
	InfraTenantFieldGrantedTo       InfraTenantField = "granted_to"
	InfraTenantFieldDefaultProvider InfraTenantField = "default_provider_id"
	InfraTenantFieldState           InfraTenantField = "state"
	InfraTenantFieldLastDiff        InfraTenantField = "last_diff"
	InfraTenantFieldLastDiffAt      InfraTenantField = "last_diff_at"

	BlockTemplateFieldName                BlockTemplateField = "name"
	BlockTemplateFieldFormFields          BlockTemplateField = "form_fields"
	BlockTemplateFieldValidatorType       BlockTemplateField = "validator_type"
	BlockTemplateFieldValidatorDataSource BlockTemplateField = "validator_data_source"
	BlockTemplateFieldValidatorPath       BlockTemplateField = "validator_path"
	BlockTemplateFieldValidatorContext    BlockTemplateField = "validator_context"
	BlockTemplateFieldIaCDataSource       BlockTemplateField = "iac_data_source_id"
	BlockTemplateFieldIaCPath             BlockTemplateField = "iac_path"

	BlockFieldName               BlockField = "name"
	BlockFieldValues             BlockField = "values"
	BlockFieldStatus             BlockField = "status"
	BlockFieldRequiresValidation BlockField = "requires_validation"
)

var AllUserUpdateFields []UserField = []UserField{
	UserFieldEmail,
	UserFieldPassword,
	UserFieldIsSuperuser,
}

var AllTeamUpdateFields []TeamField = []TeamField{
	TeamFieldShortName,
	TeamFieldFullName,
}

var AllDataFileUpdateFields []DataFileField = []DataFileField{
	DataFileFieldPath,
	DataFileFieldData,
	DataFileFieldChecksum,
}

var AllDataSourceUpdateFields []DataSourceField = []DataSourceField{
	DataSourceFieldName,
	DataSourceFieldTypeValues,
}

var AllProviderTypeUpdateFields []ProviderTypeField = []ProviderTypeField{
	ProviderTypeFieldVersion,
	ProviderTypeFieldSchema,
	ProviderTypeFieldSchemaIsSyncing,
}

var AllProviderUpdateFields []ProviderField = []ProviderField{
	ProviderFieldName,
	ProviderFieldValues,
}

var AllInfraUpdateFields []InfraField = []InfraField{
	InfraFieldTeamID,
	InfraFieldName,
	InfraFieldDescription,
	InfraFieldExecutable,
	InfraFieldType,
	InfraFieldDedupIsSuffix,
	InfraFieldDedupLength,
}

var AllInfraTenantUpdateFields []InfraTenantField = []InfraTenantField{
	InfraTenantFieldName,
	InfraTenantFieldDeduplicator,
	InfraTenantFieldGrantedTo,
	InfraTenantFieldDefaultProvider,
	InfraTenantFieldState,
	InfraTenantFieldLastDiff,
	InfraTenantFieldLastDiffAt,
}

var AllBlockTemplateUpdateFields []BlockTemplateField = []BlockTemplateField{
	BlockTemplateFieldName,
	BlockTemplateFieldFormFields,
	BlockTemplateFieldValidatorType,
	BlockTemplateFieldValidatorDataSource,
	BlockTemplateFieldValidatorPath,
	BlockTemplateFieldValidatorContext,
	BlockTemplateFieldIaCDataSource,
	BlockTemplateFieldIaCPath,
}

var AllBlockUpdateFields []BlockField = []BlockField{
	BlockFieldName,
	BlockFieldValues,
	BlockFieldStatus,
	BlockFieldRequiresValidation,
}
