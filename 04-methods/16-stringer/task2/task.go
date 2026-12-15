package task2

// Person — человек.
type Person struct {
	Name string
	Age  int
}

// String возвращает "Alice (30)".
func (p Person) String() string {
	// TODO
	return ""
}

// Point — точка.
type Point struct {
	X, Y int
}

// String возвращает "(3, 4)".
func (p Point) String() string {
	// TODO
	return ""
}

// Range — диапазон.
type Range struct {
	From, To int
}

// String возвращает "[1..10]" или "empty" для From > To.
func (r Range) String() string {
	// TODO
	return ""
}
