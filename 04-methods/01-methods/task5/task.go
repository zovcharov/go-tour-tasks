package task5

// Vec — двумерный вектор.
type Vec struct {
	X float64
	Y float64
}

// Norm возвращает длину вектора.
func (v Vec) Norm() float64 {
	// TODO
	return -1
}

// Dot возвращает скалярное произведение.
func (v Vec) Dot(w Vec) float64 {
	// TODO
	return -1
}

// Add возвращает сумму векторов.
func (v Vec) Add(w Vec) Vec {
	// TODO
	return Vec{}
}

// Normalize возвращает единичный вектор в том же направлении.
func (v Vec) Normalize() Vec {
	// TODO
	return Vec{}
}

// AngleCos возвращает косинус угла между векторами.
func (v Vec) AngleCos(w Vec) float64 {
	// TODO
	return 99
}
