package repository

type teamAccess struct {
	UserID int64
}

type blockValues struct {
	Values map[string][]string
}

type complexFilters struct {
	TeamAccess           *teamAccess
	DataSourceReadAccess *teamAccess
	BlockValues          *blockValues
	AuditObjects         []AuditObject
}
