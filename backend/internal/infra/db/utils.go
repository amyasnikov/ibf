package db

func getPageOffset(page int, pageSize int) int {
	return (page - 1) * pageSize
}
