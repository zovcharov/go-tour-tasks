package task3

import (
	"image"
	"image/color"
)

// Checker — шахматная доска.
type Checker struct {
	Width, Height int
	CellSize      int
}

// ColorModel возвращает GrayModel.
func (c Checker) ColorModel() color.Model {
	// TODO
	return nil
}

// Bounds возвращает границы.
func (c Checker) Bounds() image.Rectangle {
	// TODO
	return image.Rectangle{}
}

// At возвращает цвет пикселя.
func (c Checker) At(x, y int) color.Color {
	return color.Gray{} // TODO
}

// CountBlack считает чёрные пиксели.
func CountBlack(img image.Image) int {
	// TODO
	return -1
}

// CountWhite считает белые пиксели.
func CountWhite(img image.Image) int {
	// TODO
	return -1
}
