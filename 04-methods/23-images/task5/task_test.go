package task5

import (
	"image"
	"image/color"
	"testing"
)

func TestNewSolidImage(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	img := NewSolidImage(4, 3, red)
	if img == nil {
		t.Fatal("NewSolidImage = nil")
	}
	if got := BoundsOf(img); got != image.Rect(0, 0, 4, 3) {
		t.Errorf("Bounds = %v", got)
	}
	if Width(img) != 4 || Height(img) != 3 {
		t.Errorf("Width/Height = %d/%d", Width(img), Height(img))
	}
	// все пиксели красные
	if !IsUniform(img, red) {
		t.Error("изображение не однородное")
	}
}

func TestColorAt(t *testing.T) {
	blue := color.RGBA{0, 0, 255, 255}
	img := NewSolidImage(2, 2, blue)
	if got := ColorAt(img, 1, 1); got != blue {
		t.Errorf("ColorAt(1,1) = %v", got)
	}
	// вне границ
	if got := ColorAt(img, 5, 5); got != (color.RGBA{}) {
		t.Errorf("ColorAt(вне) = %v", got)
	}
	if got := ColorAt(img, -1, 0); got != (color.RGBA{}) {
		t.Errorf("ColorAt(-1,0) = %v", got)
	}
}

func TestIsUniform(t *testing.T) {
	img := NewSolidImage(3, 3, color.RGBA{10, 20, 30, 255})
	if !IsUniform(img, color.RGBA{10, 20, 30, 255}) {
		t.Error("IsUniform = false")
	}
	if IsUniform(img, color.RGBA{0, 0, 0, 255}) {
		t.Error("IsUniform(другой цвет) = true")
	}
	// меняем один пиксель
	img.Set(1, 1, color.RGBA{99, 99, 99, 255})
	if IsUniform(img, color.RGBA{10, 20, 30, 255}) {
		t.Error("IsUniform после изменения = true")
	}
}
