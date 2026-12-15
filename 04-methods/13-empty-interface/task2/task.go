package task2

// Box — контейнер для значения любого типа.
type Box struct {
	value any
}

// NewBox создаёт коробку со значением.
func NewBox(v any) *Box {
	// TODO
	return nil
}

// Get возвращает значение.
func (b *Box) Get() any {
	// TODO
	return nil
}

// Set устанавливает значение.
func (b *Box) Set(v any) {
	// TODO
}

// IsEmpty возвращает true, если значение nil.
func (b *Box) IsEmpty() bool {
	// TODO
	return false
}

// Type возвращает имя типа значения.
func (b *Box) Type() string {
	// TODO
	return ""
}

// String возвращает строковое представление коробки.
func (b *Box) String() string {
	// TODO
	return ""
}
