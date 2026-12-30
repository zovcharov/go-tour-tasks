package task4

import (
	"math"
)

func min(a, b int) int {
	return int(math.Min(float64(a), float64(b)))
}

func max(a, b int) int {
	return int(math.Max(float64(a), float64(b)))
}

// Clamp зажимает x в диапазон [lo, hi].
func Clamp(x, lo, hi int) int {
	b := max(x, lo)

	return min(b, hi)
}
