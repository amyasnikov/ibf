package repository

type DataSourceField string

var (
	DataSourceFieldName       DataSourceField = "name"
	DataSourceFieldTypeValues DataSourceField = "type_values"
)

var AllDataSourceUpdateFields []DataSourceField = []DataSourceField{
	DataSourceFieldName,
	DataSourceFieldTypeValues,
}
