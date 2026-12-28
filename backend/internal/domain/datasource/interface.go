package datasource

type CodeValidator interface {
	ValidateCode() error
}

// specificDataSource is a data source parsed into the representation of its concrete type.
type specificDataSource interface {
	Validate() error
	TypeValues() map[string]any
	PublicTypeValues() map[string]any
	SecretValues() map[string]any
}
