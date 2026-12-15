package task2

// Config — конфигурация сервиса.
type Config struct {
	Host  string
	Port  int
	Debug bool
}

// DefaultConfig возвращает конфигурацию по умолчанию.
func DefaultConfig() Config {
	// TODO
	return Config{}
}

// ProductionConfig возвращает боевую конфигурацию.
func ProductionConfig() Config {
	// TODO
	return Config{}
}

// DebugConfig возвращает конфигурацию для отладки.
func DebugConfig() Config {
	// TODO
	return Config{}
}
