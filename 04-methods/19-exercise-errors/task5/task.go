package task5

// TempError — временная ошибка.
type TempError struct {
	Msg string
}

// Error возвращает текст ошибки.
func (e *TempError) Error() string {
	// TODO
	return ""
}

// FatalError — фатальная ошибка.
type FatalError struct {
	Msg string
}

// Error возвращает текст ошибки.
func (e *FatalError) Error() string {
	// TODO
	return ""
}

// IsTemporary проверяет, временная ли ошибка.
func IsTemporary(err error) bool {
	// TODO
	return false
}

// IsFatal проверяет, фатальная ли ошибка.
func IsFatal(err error) bool {
	// TODO
	return false
}

// Retry выполняет операцию с повторными попытками.
func Retry(operation func() error, maxAttempts int) error {
	// TODO
	return nil
}
