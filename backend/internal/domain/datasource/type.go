package datasource

import (
	"errors"
)

type DataSourceType string

const (
	DataSourceTypeLocal DataSourceType = "local"
	DataSourceTypeGit   DataSourceType = "git"
	DataSourceTypeREST  DataSourceType = "rest"
)

func (t DataSourceType) IsValid() bool {
	switch t {
	case DataSourceTypeLocal, DataSourceTypeGit, DataSourceTypeREST:
		return true
	default:
		return false
	}
}

func (t DataSourceType) String() string { return string(t) }

func ParseDataSourceType(s string) (DataSourceType, error) {
	t := DataSourceType(s)
	if !t.IsValid() {
		return "", errors.New("invalid datasource type")
	}
	return t, nil
}
