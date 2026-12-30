package task1

import (
	"math"
)

// Max возвращает большее из двух чисел.
func Max(a, b int) int {
	return int(math.Max(float64(a), float64(b)))
}

// Min возвращает меньшее из двух чисел.
func Min(a, b int) int {
	return int(math.Min(float64(a), float64(b)))
}
