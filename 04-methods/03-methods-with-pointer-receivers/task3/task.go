package task3

// List — список целых чисел.
type List struct {
	items []int
}

// NewList создаёт пустой список.
func NewList() *List {
	return &List{} // TODO
}

// Add добавляет элемент в конец.
func (l *List) Add(x int) {
	// TODO
}

// AddAll добавляет несколько элементов.
func (l *List) AddAll(xs ...int) {
	// TODO
}

// RemoveAt удаляет элемент по индексу.
func (l *List) RemoveAt(i int) bool {
	// TODO
	return false
}

// Len возвращает длину списка.
func (l List) Len() int {
	// TODO
	return -1
}

// Sum возвращает сумму элементов.
func (l List) Sum() int {
	// TODO
	return -1
}

// Items возвращает копию элементов.
func (l List) Items() []int {
	return make([]int, len(l.items)) // TODO: скопируйте значения
}
