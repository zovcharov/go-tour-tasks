package task5

// Rect — прямоугольник.
type Rect struct {
	W float64
	H float64
}

// Scale масштабирует стороны на k.
func Scale(r *Rect, k float64) {
	// TODO
}

// IsSquare возвращает true, если стороны равны.
func IsSquare(r *Rect) bool {
	// TODO
	return false
}

// Normalize приводит к виду W >= H.
func Normalize(r *Rect) {
	// TODO
}
