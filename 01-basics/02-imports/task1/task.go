package task1

import (
	"math"
)

// Hypotenuse возвращает длину гипотенузы: sqrt(a*a + b*b).
func Hypotenuse(a, b float64) float64 {
	return math.Sqrt(math.Pow(a, 2) + math.Pow(b, 2))
}
