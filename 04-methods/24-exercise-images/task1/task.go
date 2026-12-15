package task1

import (
	"image"
	"image/color"
)

// Image — изображение с вычисляемыми пикселями.
type Image struct {
	Width, Height int
}

// ColorModel возвращает модель цвета.
func (m Image) ColorModel() color.Model {
	// TODO
	return nil
}

// Bounds возвращает границы изображения.
func (m Image) Bounds() image.Rectangle {
	// TODO
	return image.Rectangle{}
}

// At возвращает цвет пикселя: RGBA{uint8(x*x), uint8(y*y), 255, 255}.
func (m Image) At(x, y int) color.Color {
	// TODO
	return nil
}
