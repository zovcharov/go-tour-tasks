package task3

// Plugin — плагин системы.
type Plugin interface {
	Name() string
	Run() string
}

// Greeter — плагин приветствия.
type Greeter struct{}

// Name возвращает имя плагина.
func (g Greeter) Name() string {
	// TODO
	return ""
}

// Run запускает плагин.
func (g Greeter) Run() string {
	// TODO
	return ""
}

// Registry — реестр плагинов.
type Registry struct {
	plugins map[string]Plugin
}

// NewRegistry создаёт реестр.
func NewRegistry() *Registry {
	// TODO
	return nil
}

// Register добавляет плагин.
func (r *Registry) Register(p Plugin) {
	// TODO
}

// Find ищет плагин по имени (nil-интерфейс, если не найден).
func (r *Registry) Find(name string) Plugin {
	// TODO
	return nil
}

// RunIfFound запускает плагин, если он найден.
func RunIfFound(r *Registry, name string) string {
	// TODO
	return ""
}
