package task1

// Fahrenheit — температура в Фаренгейтах.
type Fahrenheit float64

// Celsius переводит в Цельсий.
func (f Fahrenheit) Celsius() float64 {
	return (float64(f) - 32) * 5 / 9
}

// Kelvin — температура в кельвинах.
type Kelvin float64

// Celsius переводит в Цельсий.
func (k Kelvin) Celsius() float64 {
	return float64(k) - 273.15
}

// Measurable — то, что можно измерить в градусах Цельсия.
type Measurable interface {
	Celsius() float64
}

// ToCelsiusList переводит все измерения в Цельсий.
func ToCelsiusList(items []Measurable) []float64 {
	// TODO
	return nil
}

// Hottest возвращает самое горячее измерение (nil для пустого).
func Hottest(items []Measurable) Measurable {
	// TODO
	return nil
}
