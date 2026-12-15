package task1

// Shape — фигура с площадью.
type Shape interface {
	Area() float64
}

// Circle — круг.
type Circle struct {
	R float64
}

// Area возвращает площадь круга.
func (c Circle) Area() float64 {
	// TODO
	return -1
}

// Rect — прямоугольник.
type Rect struct {
	W float64
	H float64
}

// Area возвращает площадь прямоугольника.
func (r Rect) Area() float64 {
	// TODO
	return -1
}

// TotalArea возвращает суммарную площадь фигур.
func TotalArea(shapes []Shape) float64 {
	// TODO
	return -1
}

// Largest возвращает фигуру с максимальной площадью (nil для пустого).
func Largest(shapes []Shape) Shape {
	// TODO
	return nil
}

// CountByArea считает фигуры с площадью >= min.
func CountByArea(shapes []Shape, min float64) int {
	// TODO
	return -1
}
