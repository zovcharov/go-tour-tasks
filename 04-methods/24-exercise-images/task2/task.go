package task2

import (
	"image"
	"image/color"
)

// Gradient — изображение-градиент.
type Gradient struct {
	Width, Height int
	Horizontal    bool
}

// ColorModel возвращает GrayModel.
func (g Gradient) ColorModel() color.Model {
	// TODO
	return nil
}

// Bounds возвращает границы.
func (g Gradient) Bounds() image.Rectangle {
	// TODO
	return image.Rectangle{}
}

// At возвращает яркость пикселя.
func (g Gradient) At(x, y int) color.Color {
	return color.Gray{} // TODO
}
