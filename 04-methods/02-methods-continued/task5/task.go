package task5

// StringSet — множество строк.
type StringSet map[string]bool

// NewStringSet создаёт пустое множество.
func NewStringSet() StringSet {
	// TODO
	return nil
}

// Add добавляет элемент.
func (s StringSet) Add(v string) {
	// TODO
}

// Remove удаляет элемент.
func (s StringSet) Remove(v string) {
	// TODO
}

// Has проверяет наличие элемента.
func (s StringSet) Has(v string) bool {
	// TODO
	return false
}

// Len возвращает размер множества.
func (s StringSet) Len() int {
	// TODO
	return -1
}

// ToSlice возвращает отсортированный слайс элементов.
func (s StringSet) ToSlice() []string {
	// TODO
	return nil
}

// Union возвращает объединение множеств (новое).
func (s StringSet) Union(other StringSet) StringSet {
	// TODO
	return nil
}
