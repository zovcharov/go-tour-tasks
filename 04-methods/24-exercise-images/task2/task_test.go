package task2

import (
	"image"
	"image/color"
	"testing"
)

func gray(img image.Image, x, y int) uint8 {
	return img.At(x, y).(color.Gray).Y
}

func TestHorizontalGradient(t *testing.T) {
	g := Gradient{Width: 256, Height: 10, Horizontal: true}
	if got := gray(g, 0, 0); got != 0 {
		t.Errorf("At(0) = %d, want 0", got)
	}
	if got := gray(g, 255, 0); got != 255 {
		t.Errorf("At(255) = %d, want 255", got)
	}
	if got := gray(g, 128, 0); got != 128 {
		t.Errorf("At(128) = %d, want 128", got)
	}
	// по вертикали одинаково
	if gray(g, 100, 0) != gray(g, 100, 9) {
		t.Error("горизонтальный градиент меняется по Y")
	}
}

func TestVerticalGradient(t *testing.T) {
	g := Gradient{Width: 10, Height: 256, Horizontal: false}
	if got := gray(g, 0, 0); got != 0 {
		t.Errorf("At(y=0) = %d", got)
	}
	if got := gray(g, 0, 255); got != 255 {
		t.Errorf("At(y=255) = %d", got)
	}
	// по горизонтали одинаково
	if gray(g, 0, 100) != gray(g, 9, 100) {
		t.Error("вертикальный градиент меняется по X")
	}
}

func TestSingleColumn(t *testing.T) {
	g := Gradient{Width: 1, Height: 5, Horizontal: true}
	if got := gray(g, 0, 0); got != 255 {
		t.Errorf("Width=1: %d, want 255", got)
	}
}

func TestBounds(t *testing.T) {
	g := Gradient{Width: 30, Height: 20}
	if got := g.Bounds(); got != image.Rect(0, 0, 30, 20) {
		t.Errorf("Bounds = %v", got)
	}
}
