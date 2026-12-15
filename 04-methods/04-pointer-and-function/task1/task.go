package task1

// Point — точка на плоскости.
type Point struct {
	X float64
	Y float64
}

// ScaleFunc масштабирует точку (функция).
func ScaleFunc(p *Point, k float64) {
	// TODO
}

// Scale масштабирует точку (метод).
func (p *Point) Scale(k float64) {
	// TODO
}

// NormFunc возвращает длину вектора (функция).
func NormFunc(p Point) float64 {
	// TODO
	return -1
}

// Norm возвращает длину вектора (метод).
func (p Point) Norm() float64 {
	// TODO
	return -1
}
