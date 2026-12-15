package task3

// Point — точка.
type Point struct {
	X int
	Y int
}

// Sum возвращает сумму координат.
func (p Point) Sum() int {
	// TODO
	return -1
}

// Move сдвигает точку.
func (p *Point) Move(dx, dy int) {
	// TODO
}

// SumExplicit вызывает Sum через явное разыменование.
func SumExplicit(p *Point) int {
	// TODO
	return -1
}

// SumShort вызывает Sum через неявное разыменование.
func SumShort(p *Point) int {
	// TODO
	return -1
}

// MoveExplicit вызывает Move через явное разыменование.
func MoveExplicit(p *Point, dx, dy int) {
	// TODO
}
