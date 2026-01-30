package db

func getPageOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}
