package task5

// Logger — простой лог.
type Logger struct {
	entries []string
}

// NewLogger создаёт пустой лог.
func NewLogger() *Logger {
	// TODO
	return nil
}

// Log добавляет запись.
func (l *Logger) Log(msg string) {
	// TODO
}

// Count возвращает число записей.
func (l *Logger) Count() int {
	// TODO
	return -1
}

// Last возвращает последнюю запись.
func (l *Logger) Last() string {
	// TODO
	return "x"
}

// All возвращает все записи.
func (l *Logger) All() []string {
	// TODO
	return nil
}
