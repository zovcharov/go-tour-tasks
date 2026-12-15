package task4

// ValidationError — ошибка валидации поля.
type ValidationError struct {
	Field   string
	Message string
}

// Error возвращает текст ошибки.
func (e *ValidationError) Error() string {
	// TODO
	return ""
}

// ValidateUser проверяет пользователя.
func ValidateUser(name string, age int) error {
	// TODO
	return nil
}

// AsValidationError извлекает ValidationError из ошибки.
func AsValidationError(err error) (*ValidationError, bool) {
	// TODO: errors.As
	return nil, false
}
