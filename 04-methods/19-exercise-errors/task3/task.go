package task3

// HTTPError — ошибка HTTP-запроса.
type HTTPError struct {
	StatusCode int
	URL        string
}

// Error возвращает текст ошибки.
func (e *HTTPError) Error() string {
	// TODO
	return ""
}

// CheckResponse проверяет статус ответа.
func CheckResponse(url string, statusCode int) error {
	// TODO
	return nil
}

// IsClientError проверяет на 4xx.
func IsClientError(err error) bool {
	// TODO
	return false
}

// IsServerError проверяет на 5xx.
func IsServerError(err error) bool {
	// TODO
	return false
}

// StatusOf извлекает код статуса.
func StatusOf(err error) int {
	// TODO
	return -1
}
