package task5

// Counter — счётчик.
type Counter struct {
	N int
}

// IncBad увеличивает копию и возвращает её (оригинал не меняется).
func (c Counter) IncBad() Counter {
	// TODO
	return Counter{}
}

// IncGood увеличивает оригинал.
func (c *Counter) IncGood() {
	// TODO
}

// DoubleIt удваивает значение счётчика через указатель.
func DoubleIt(c *Counter) {
	// TODO
}
