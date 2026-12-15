package task5

import (
	"image"
	"image/color"
)

// NewSolidImage создаёт изображение, залитое цветом.
func NewSolidImage(w, h int, c color.Color) *image.RGBA {
	return image.NewRGBA(image.Rectangle{}) // TODO: заполните цветом c
}

// BoundsOf возвращает границы изображения.
func BoundsOf(img image.Image) image.Rectangle {
	// TODO
	return image.Rectangle{}
}

// ColorAt возвращает цвет пикселя (вне границ — color.RGBA{}).
func ColorAt(img image.Image, x, y int) color.Color {
	// TODO
	return nil
}

// Width возвращает ширину.
func Width(img image.Image) int {
	// TODO
	return -1
}

// Height возвращает высоту.
func Height(img image.Image) int {
	// TODO
	return -1
}

// IsUniform проверяет, что все пиксели равны c.
func IsUniform(img image.Image, c color.Color) bool {
	// TODO
	return false
}
