package task1

// Point — точка на плоскости.
type Point struct {
	X int
	Y int
}

// NewPoint создаёт точку литералом с именами полей.
func NewPoint(x, y int) Point {
	// TODO
	return Point{}
}

// Origin возвращает начало координат (нулевой литерал).
func Origin() Point {
	// TODO
	return Point{1, 1}
}

// Unit возвращает точку (1, 1).
func Unit() Point {
	// TODO
	return Point{}
}
