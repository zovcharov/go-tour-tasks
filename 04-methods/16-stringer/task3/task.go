package task3

// Counter — счётчик.
type Counter struct {
	N int
}

// String возвращает "Counter(N)" (nil -> "Counter(nil)").
func (c *Counter) String() string {
	// TODO
	return ""
}

// Inc увеличивает счётчик.
func (c *Counter) Inc() {
	// TODO
}

// Temp — температура.
type Temp float64

// String возвращает "36.6°C".
func (t Temp) String() string {
	// TODO
	return ""
}
