package task1

// ErrNegativeSqrt — ошибка отрицательного аргумента корня.
type ErrNegativeSqrt float64

// Error возвращает текст ошибки.
func (e ErrNegativeSqrt) Error() string {
	// TODO
	return ""
}

// Sqrt вычисляет квадратный корень.
func Sqrt(x float64) (float64, error) {
	// TODO
	return -1, nil
}
