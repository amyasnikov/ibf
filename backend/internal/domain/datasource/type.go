package datasource

import "fmt"

// DataSourceType is a string-backed enum describing the kind of a datasource.
// Values are persisted (e.g. DB) and are part of the public domain model.
type DataSourceType string

const (
	DataSourceTypeLocal DataSourceType = "local"
	DataSourceTypeGit   DataSourceType = "git"
)

func (t DataSourceType) IsValid() bool {
	switch t {
	case DataSourceTypeLocal, DataSourceTypeGit:
		return true
	default:
		return false
	}
}

func (t DataSourceType) String() string { return string(t) }

func ParseDataSourceType(s string) (DataSourceType, error) {
	t := DataSourceType(s)
	if !t.IsValid() {
		return "", fmt.Errorf("invalid datasource type %q", s)
	}
	return t, nil
}
