package db

import (
	"fmt"
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type domainModel interface {
	GetID() int64
}

type field interface {
	~string
}

type fieldResolver[D domainModel, F field] struct {
	extractMapping map[F]func(D) any
}

func (r *fieldResolver[D, F]) getValue(obj D, field F) any {
	fn, ok := r.extractMapping[field]
	if !ok {
		panic(fmt.Sprintf("cannot extract field %s from %T, no mapping configured", field, obj))
	}
	return fn(obj)
}

// arg numbers start from $2
func (r *fieldResolver[D, F]) getSQL(obj D, fields []F) (string, []any) {
	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields))
	for i, field := range fields {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", string(field), i+2))
		args = append(args, r.getValue(obj, field))
	}
	return strings.Join(setClauses, ", "), args
}

// resolvers for each domain model

var dataSourceFieldResolver fieldResolver[datasource.GenericDataSource, repository.DataSourceField] = fieldResolver[datasource.GenericDataSource, repository.DataSourceField]{
	extractMapping: map[repository.DataSourceField]func(datasource.GenericDataSource) any{
		repository.DataSourceFieldName:       func(gds datasource.GenericDataSource) any { return gds.Name },
		repository.DataSourceFieldTypeValues: func(gds datasource.GenericDataSource) any { return normalizeTypeValues(gds.TypeValues) },
	},
}
