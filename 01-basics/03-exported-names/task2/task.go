package task2

// CelsiusToFahrenheit переводит градусы Цельсия в Фаренгейт.
func CelsiusToFahrenheit(c float64) float64 {
	return (c*9.0)/5.0 + 32
}

// FahrenheitToCelsius переводит градусы Фаренгейта в Цельсий.
func FahrenheitToCelsius(f float64) float64 {
	return (f - 32) * 5.0 / 9.0
}
