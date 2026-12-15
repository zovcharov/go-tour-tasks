package task2

// Valuer — источник строкового значения.
type Valuer interface {
	Value() string
}

// Config — конфигурация со значением.
type Config struct {
	v string
}

// NewConfig создаёт конфигурацию.
func NewConfig(v string) *Config {
	return &Config{v: v}
}

// Value возвращает значение (nil-безопасно).
func (c *Config) Value() string {
	// TODO: проверка c == nil
	return ""
}

// Classify определяет, что внутри интерфейса.
func Classify(v Valuer) string {
	// TODO
	return ""
}
