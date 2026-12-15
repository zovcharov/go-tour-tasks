package task2

// Counter — счётчик.
type Counter struct {
	N int
}

// Inc увеличивает счётчик.
func (c *Counter) Inc() {
	// TODO
}

// CallOnValue вызывает Inc на адресуемой переменной.
func CallOnValue() int {
	// TODO
	return -1
}

// CallOnPointer вызывает Inc через указатель.
func CallOnPointer() int {
	// TODO
	return -1
}

// CallOnField вызывает Inc на поле структуры.
func CallOnField() int {
	// TODO
	return -1
}
