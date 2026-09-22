package meta

type EntityType string

const (
	EntityTypeUser          EntityType = "user"
	EntityTypeTeam          EntityType = "team"
	EntityTypeDataSource    EntityType = "data_source"
	EntityTypeDataFile      EntityType = "data_file"
	EntityTypeInfra         EntityType = "infra"
	EntityTypeProviderType  EntityType = "provider_type"
	EntityTypeProvider      EntityType = "provider"
	EntityTypeBlockTemplate EntityType = "block_template"
	EntityTypeInfraScope    EntityType = "infra_scope"
	EntityTypeBlock         EntityType = "block"
	EntityTypeCustomFilter  EntityType = "custom_filter"
	EntityTypeJob           EntityType = "job"
)
