package task5

// Point — точка.
type Point struct {
	X int
	Y int
}

// Segment — отрезок между двумя точками.
type Segment struct {
	A Point
	B Point
}

// NewSegment создаёт отрезок из координат.
func NewSegment(x1, y1, x2, y2 int) Segment {
	// TODO: вложенный литерал Segment{A: Point{...}, B: Point{...}}
	return Segment{}
}

// Horizontal создаёт горизонтальный отрезок на высоте y.
func Horizontal(y int, x1, x2 int) Segment {
	// TODO
	return Segment{}
}

// Vertical создаёт вертикальный отрезок на x.
func Vertical(x int, y1, y2 int) Segment {
	// TODO
	return Segment{}
}

// Length возвращает длину горизонтального или вертикального отрезка.
// Для наклонного возвращает -1.
func Length(s Segment) int {
	// TODO
	return -2
}
