package task1

// Bag — мешок с числами.
type Bag struct {
	Items []int
}

// BadAdd добавляет элемент в копию (оригинал не меняется).
func (b Bag) BadAdd(x int) {
	// TODO
}

// GoodAdd добавляет элемент в оригинал.
func (b *Bag) GoodAdd(x int) {
	// TODO
}

// DemoBad демонстрирует потерю мутации (возвращает 0).
func DemoBad() int {
	// TODO
	return -1
}

// DemoGood демонстрирует рабочую мутацию (возвращает 1).
func DemoGood() int {
	// TODO
	return -1
}
