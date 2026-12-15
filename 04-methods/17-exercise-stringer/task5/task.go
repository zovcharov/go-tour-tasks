package task5

// Point — точка.
type Point struct {
	X, Y int
}

// String возвращает "(3, 4)".
func (p Point) String() string {
	// TODO
	return ""
}

// Segment — отрезок.
type Segment struct {
	A, B Point
}

// String возвращает "(0, 0)-(3, 4)".
func (s Segment) String() string {
	// TODO
	return ""
}

// Triangle — треугольник.
type Triangle struct {
	A, B, C Point
}

// String возвращает "(0, 0)-(3, 0)-(0, 4)".
func (t Triangle) String() string {
	// TODO
	return ""
}

// Polygon — многоугольник.
type Polygon struct {
	Vertices []Point
}

// String возвращает вершины через дефис.
func (p Polygon) String() string {
	// TODO
	return ""
}
