package task4

import "image/color"

// MakeRGBA создаёт цвет.
func MakeRGBA(r, g, b, a uint8) color.RGBA {
	// TODO
	return color.RGBA{}
}

// RGBAValues возвращает каналы в диапазоне 0..65535.
func RGBAValues(c color.RGBA) (r, g, b, a uint32) {
	// TODO
	return 0, 0, 0, 0
}

// MixColors усредняет два цвета.
func MixColors(a, b color.RGBA) color.RGBA {
	// TODO
	return color.RGBA{}
}

// Grayscale возвращает среднюю яркость.
func Grayscale(c color.RGBA) uint8 {
	// TODO
	return 0
}

// Invert инвертирует каналы (альфа сохраняется).
func Invert(c color.RGBA) color.RGBA {
	// TODO
	return color.RGBA{}
}

// IsOpaque возвращает true для непрозрачного цвета.
func IsOpaque(c color.RGBA) bool {
	// TODO
	return false
}
