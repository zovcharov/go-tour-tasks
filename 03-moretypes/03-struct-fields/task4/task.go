package task4

// RGB — цвет в модели RGB.
type RGB struct {
	R uint8
	G uint8
	B uint8
}

// Grayscale возвращает среднюю яркость (целочисленное среднее).
func Grayscale(c RGB) uint8 {
	// TODO
	return 0
}

// Invert возвращает инвертированный цвет.
func Invert(c RGB) RGB {
	// TODO
	return RGB{}
}

// Mix возвращает цвет, усреднённый по компонентам.
func Mix(a, b RGB) RGB {
	// TODO
	return RGB{}
}
