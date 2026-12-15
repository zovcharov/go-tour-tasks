package task1

import (
	"image"
	"image/color"
	"testing"
)

func TestImageInterface(t *testing.T) {
	// Image должен удовлетворять image.Image
	var img image.Image = Image{Width: 100, Height: 50}
	if got := img.Bounds(); got != image.Rect(0, 0, 100, 50) {
		t.Errorf("Bounds = %v", got)
	}
	if img.ColorModel() != color.RGBAModel {
		t.Error("ColorModel != RGBAModel")
	}
}

func TestAt(t *testing.T) {
	img := Image{Width: 256, Height: 256}
	cases := []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, color.RGBA{0, 0, 255, 255}},
		{1, 1, color.RGBA{1, 1, 255, 255}},
		{2, 3, color.RGBA{4, 9, 255, 255}},
		{16, 16, color.RGBA{0, 0, 255, 255}}, // 256 заворачивается в 0
		{15, 15, color.RGBA{225, 225, 255, 255}},
	}
	for _, c := range cases {
		got := img.At(c.x, c.y)
		rgba, ok := got.(color.RGBA)
		if !ok {
			t.Errorf("At(%d,%d) тип = %T", c.x, c.y, got)
			continue
		}
		if rgba != c.want {
			t.Errorf("At(%d,%d) = %v, want %v", c.x, c.y, rgba, c.want)
		}
	}
}

func TestWrapsToImage(t *testing.T) {
	// можно обернуть в любую функцию, принимающую image.Image
	img := Image{Width: 10, Height: 10}
	bounds := img.Bounds()
	if bounds.Dx() != 10 || bounds.Dy() != 10 {
		t.Errorf("bounds = %v", bounds)
	}
}
