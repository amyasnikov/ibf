package repository

type AnyField string

type UserField AnyField
type TeamField AnyField
type DataFileField AnyField
type DataSourceField AnyField
type ProviderTypeField AnyField
type ProviderField AnyField
type InfraField AnyField
type InfraScopeField AnyField
type BlockTemplateField AnyField
type BlockField AnyField
type JobField AnyField

var (
	UserFieldEmail       UserField = "email"
	UserFieldPassword    UserField = "password_hash"
	UserFieldIsSuperuser UserField = "is_superuser"

	TeamFieldShortName        TeamField = "short_name"
	TeamFieldFullName         TeamField = "full_name"
	TeamFieldAllowCreateInfra TeamField = "allow_create_infra"

	DataFileFieldPath     DataFileField = "path"
	DataFileFieldData     DataFileField = "data"
	DataFileFieldChecksum DataFileField = "checksum"

	DataSourceFieldName       DataSourceField = "name"
	DataSourceFieldTypeValues DataSourceField = "type_values"

	ProviderTypeFieldVersion         ProviderTypeField = "version"
	ProviderTypeFieldSchema          ProviderTypeField = "schema"
	ProviderTypeFieldDefaultValues   ProviderTypeField = "default_values"
	ProviderTypeFieldSecretOverrides ProviderTypeField = "secret_overrides"
	ProviderTypeFieldSyncRule        ProviderTypeField = "sync_rule"

	ProviderFieldValues        ProviderField = "values"
	ProviderFieldManagedBySync ProviderField = "managed_by_sync"

	InfraFieldTeamID                 InfraField = "team_id"
	InfraFieldProviderSyncDataSource InfraField = "provider_sync_data_source_id"
	InfraFieldName                   InfraField = "name"
	InfraFieldDescription            InfraField = "description"
	InfraFieldExecutable             InfraField = "executable"
	InfraFieldType                   InfraField = "type"
	InfraFieldDedupLength            InfraField = "dedup_length"

	InfraScopeFieldName            InfraScopeField = "name"
	InfraScopeFieldDeduplicator    InfraScopeField = "deduplicator"
	InfraScopeFieldGrantedTo       InfraScopeField = "granted_to"
	InfraScopeFieldDefaultProvider InfraScopeField = "default_provider_id"
	InfraScopeFieldState           InfraScopeField = "state"

	JobFieldStatus     JobField = "status"
	JobFieldLogs       JobField = "logs"
	JobFieldStartedAt  JobField = "started_at"
	JobFieldFinishedAt JobField = "finished_at"
	JobFieldOutput     JobField = "output"

	BlockTemplateFieldName                BlockTemplateField = "name"
	BlockTemplateFieldFormFields          BlockTemplateField = "form_fields"
	BlockTemplateFieldValidatorType       BlockTemplateField = "validator_type"
	BlockTemplateFieldValidatorDataSource BlockTemplateField = "validator_data_source"
	BlockTemplateFieldValidatorPath       BlockTemplateField = "validator_path"
	BlockTemplateFieldValidatorContext    BlockTemplateField = "validator_context"
	BlockTemplateFieldIaCDataSource       BlockTemplateField = "iac_data_source_id"
	BlockTemplateFieldIaCPath             BlockTemplateField = "iac_path"

	BlockFieldName    BlockField = "name"
	BlockFieldValues  BlockField = "values"
	BlockFieldStatus  BlockField = "status"
	BlockFieldOutputs BlockField = "outputs"
)

var AllUserUpdateFields []UserField = []UserField{
	UserFieldEmail,
	UserFieldPassword,
	UserFieldIsSuperuser,
}

var AllTeamUpdateFields []TeamField = []TeamField{
	TeamFieldShortName,
	TeamFieldFullName,
	TeamFieldAllowCreateInfra,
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
	ProviderTypeFieldDefaultValues,
	ProviderTypeFieldSecretOverrides,
}

var AllProviderUpdateFields []ProviderField = []ProviderField{
	ProviderFieldValues,
}

var AllInfraUpdateFields []InfraField = []InfraField{
	InfraFieldTeamID,
	InfraFieldName,
	InfraFieldDescription,
	InfraFieldExecutable,
	InfraFieldType,
	InfraFieldDedupLength,
}

var AllInfraScopeUpdateFields []InfraScopeField = []InfraScopeField{
	InfraScopeFieldName,
	InfraScopeFieldDeduplicator,
	InfraScopeFieldGrantedTo,
	InfraScopeFieldDefaultProvider,
	InfraScopeFieldState,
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
}
