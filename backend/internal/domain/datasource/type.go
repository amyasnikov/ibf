package datasource

import "github.com/amyasnikov/iacinator/internal/domain/meta"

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
		return "", meta.NewFieldError("type", "invalid datasource type")
	}
	return t, nil
}
