package task2

// Point — точка на плоскости.
type Point struct {
	X float64
	Y float64
}

// Abs возвращает расстояние от начала координат.
func (p Point) Abs() float64 {
	// TODO
	return -1
}

// Add возвращает сумму точек.
func (p Point) Add(q Point) Point {
	// TODO
	return Point{}
}

// Scale масштабирует координаты.
func (p Point) Scale(k float64) Point {
	// TODO
	return Point{}
}

// IsOrigin возвращает true для начала координат.
func (p Point) IsOrigin() bool {
	// TODO
	return false
}
