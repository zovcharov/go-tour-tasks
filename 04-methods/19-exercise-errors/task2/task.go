package task2

// ParseError — ошибка разбора значения.
type ParseError struct {
	Input  string
	Reason string
}

// Error возвращает текст ошибки.
func (e *ParseError) Error() string {
	// TODO
	return ""
}

// ParsePositiveInt разбирает положительное число.
func ParsePositiveInt(s string) (int, error) {
	// TODO
	return -1, nil
}

// ParseBoolStrict разбирает булево значение.
func ParseBoolStrict(s string) (bool, error) {
	// TODO
	return false, nil
}
