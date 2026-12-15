package task1

// Vertex — точка на плоскости.
type Vertex struct {
	X float64
	Y float64
}

// Abs возвращает расстояние от начала координат.
func (v Vertex) Abs() float64 {
	// TODO
	return -1
}

// UseValue вызывает Abs через значение.
func UseValue(v Vertex) float64 {
	// TODO
	return -1
}

// UsePointer вызывает Abs через указатель.
func UsePointer(p *Vertex) float64 {
	// TODO
	return -1
}

// SumBoth суммирует Abs значения и указателя.
func SumBoth(v Vertex, p *Vertex) float64 {
	// TODO
	return -1
}
