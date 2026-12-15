package task4

// Env — параметры окружения.
type Env struct {
	Host  string
	Port  int
	Debug bool
}

// DefaultEnv возвращает map с тремя окружениями: dev, staging, prod.
func DefaultEnv() map[string]Env {
	// TODO: литерал map[string]Env
	return nil
}

// GetEnv возвращает окружение по имени.
func GetEnv(name string) (Env, bool) {
	// TODO
	return Env{}, false
}
