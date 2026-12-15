package task2

const (
	StatusOK       = 200
	StatusNotFound = 404
	StatusServerError = 500
)

// IsSuccess возвращает true для кодов 200-299.
func IsSuccess(code int) bool {
	// TODO: реализуйте функцию
	return false
}

// IsClientError возвращает true для кодов 400-499.
func IsClientError(code int) bool {
	// TODO: реализуйте функцию
	return false
}

// StatusCategory возвращает категорию статуса.
func StatusCategory(code int) string {
	// TODO: реализуйте функцию
	return ""
}
