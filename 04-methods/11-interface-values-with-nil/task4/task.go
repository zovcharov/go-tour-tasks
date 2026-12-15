package task4

// Handler — обработчик строк.
type Handler interface {
	Handle(input string) string
}

// UpperHandler — переводит в верхний регистр.
type UpperHandler struct{}

// Handle реализует обработку.
func (h *UpperHandler) Handle(input string) string {
	// TODO
	return ""
}

// LowerHandler — переводит в нижний регистр.
type LowerHandler struct{}

// Handle реализует обработку.
func (h *LowerHandler) Handle(input string) string {
	// TODO
	return ""
}

// HandlerFor возвращает обработчик по имени.
// Для неизвестного kind возвращает (*UpperHandler)(nil).
func HandlerFor(kind string) Handler {
	return (*UpperHandler)(nil) // TODO
}

// Process обрабатывает input через h (nil-интерфейс -> input без изменений).
func Process(h Handler, input string) string {
	// TODO
	return ""
}
