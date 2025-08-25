package helpers

func SetOffsetPagination(page int, limit int) (offset int) {
	offset = (page - 1) * limit
	return
}
