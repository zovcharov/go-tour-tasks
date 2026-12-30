package task2

import (
	"math"
)

// CircleArea возвращает площадь круга радиуса r.
func CircleArea(r float64) float64 {
	return math.Pi * math.Pow(r, 2)
}

// CircleCircumference возвращает длину окружности радиуса r.
func CircleCircumference(r float64) float64 {
	return 2 * math.Pi * r
}
