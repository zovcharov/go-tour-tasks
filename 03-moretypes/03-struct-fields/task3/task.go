package task3

// Vec — трёхмерный вектор.
type Vec struct {
	X float64
	Y float64
	Z float64
}

// Dot возвращает скалярное произведение.
func Dot(a, b Vec) float64 {
	// TODO
	return -1
}

// Norm возвращает длину вектора.
func Norm(a Vec) float64 {
	// TODO: math.Sqrt(Dot(a, a))
	return -1
}

// IsZero возвращает true для нулевого вектора.
func IsZero(a Vec) bool {
	// TODO
	return false
}
