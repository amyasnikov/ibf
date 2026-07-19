package datasource

type CodeValidator interface {
	ValidateCode() error
}
