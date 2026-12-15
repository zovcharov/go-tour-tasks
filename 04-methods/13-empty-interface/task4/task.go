package task4

// EventBus — шина событий.
type EventBus struct {
	events []any
}

// NewEventBus создаёт шину.
func NewEventBus() *EventBus {
	// TODO
	return nil
}

// Emit публикует событие.
func (b *EventBus) Emit(event any) {
	// TODO
}

// Events возвращает все события.
func (b *EventBus) Events() []any {
	// TODO
	return nil
}

// Count возвращает число событий.
func (b *EventBus) Count() int {
	// TODO
	return -1
}

// LastOfType возвращает последнее событие типа typeName.
func (b *EventBus) LastOfType(typeName string) any {
	// TODO
	return nil
}

// Clear очищает шину.
func (b *EventBus) Clear() {
	// TODO
}
