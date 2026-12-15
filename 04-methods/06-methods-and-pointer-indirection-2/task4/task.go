package task4

// Config — конфигурация.
type Config struct {
	Debug   bool
	Retries int
}

// NewConfig создаёт конфигурацию по умолчанию.
func NewConfig() *Config {
	return &Config{} // TODO
}

// EnableDebug включает отладку.
func (c *Config) EnableDebug() {
	// TODO
}

// Retry тратит одну попытку.
func (c *Config) Retry() bool {
	// TODO
	return false
}

// String возвращает строковое представление.
func (c Config) String() string {
	// TODO
	return ""
}

// Merge копирует настройки src в dst.
func Merge(dst, src *Config) {
	// TODO
}
