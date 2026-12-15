package task4

// MultiError — несколько ошибок в одной.
type MultiError struct {
	Errors []error
}

// Error возвращает объединённый текст ошибок.
func (m *MultiError) Error() string {
	// TODO
	return ""
}

// ValidateForm валидирует форму, собирая все ошибки.
func ValidateForm(name, email string, age int) error {
	// TODO
	return nil
}
