package task5

import (
	"image"
	"image/color"
	"testing"
)

// makeTestImage создаёт 2x2: красный, зелёный / синий, белый.
func makeTestImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})   // красный
	img.Set(1, 0, color.RGBA{0, 255, 0, 255})   // зелёный
	img.Set(0, 1, color.RGBA{0, 0, 255, 255})   // синий
	img.Set(1, 1, color.RGBA{255, 255, 255, 255}) // белый
	return img
}

func rgbaAt(img image.Image, x, y int) color.RGBA {
	r, g, b, a := img.At(x, y).RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func TestFlipHorizontal(t *testing.T) {
	got := FlipHorizontal(makeTestImage())
	if got.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Errorf("Bounds = %v", got.Bounds())
	}
	// (0,0) <-> (1,0)
	if c := rgbaAt(got, 0, 0); c != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("(0,0) = %v", c)
	}
	if c := rgbaAt(got, 1, 0); c != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("(1,0) = %v", c)
	}
	// нижняя строка тоже отражена
	if c := rgbaAt(got, 0, 1); c != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("(0,1) = %v", c)
	}
}

func TestFlipVertical(t *testing.T) {
	got := FlipVertical(makeTestImage())
	if c := rgbaAt(got, 0, 0); c != (color.RGBA{0, 0, 255, 255}) {
		t.Errorf("(0,0) = %v", c)
	}
	if c := rgbaAt(got, 0, 1); c != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("(0,1) = %v", c)
	}
}

func TestRotate90(t *testing.T) {
	// 2x2 -> 2x2; для прямоугольника 3x1 -> 1x3
	wide := image.NewRGBA(image.Rect(0, 0, 3, 1))
	wide.Set(0, 0, color.RGBA{255, 0, 0, 255})
	wide.Set(1, 0, color.RGBA{0, 255, 0, 255})
	wide.Set(2, 0, color.RGBA{0, 0, 255, 255})
	got := Rotate90(wide)
	if got.Bounds().Dx() != 1 || got.Bounds().Dy() != 3 {
		t.Fatalf("Bounds = %v, want 1x3", got.Bounds())
	}
	// поворот по часовой: левый столбец снизу вверх становится верхней строкой
	if c := rgbaAt(got, 0, 0); c != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("(0,0) = %v", c)
	}
	if c := rgbaAt(got, 0, 1); c != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("(0,1) = %v", c)
	}
	if c := rgbaAt(got, 0, 2); c != (color.RGBA{0, 0, 255, 255}) {
		t.Errorf("(0,2) = %v", c)
	}
}

func TestCrop(t *testing.T) {
	src := makeTestImage()
	got := Crop(src, image.Rect(1, 0, 2, 2))
	if got.Bounds() != image.Rect(0, 0, 1, 2) {
		t.Errorf("Bounds = %v", got.Bounds())
	}
	// вырезан правый столбец: зелёный сверху, белый снизу
	if c := rgbaAt(got, 0, 0); c != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("(0,0) = %v", c)
	}
	if c := rgbaAt(got, 0, 1); c != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("(0,1) = %v", c)
	}
	// область за границами — пересечение
	got2 := Crop(src, image.Rect(0, 0, 100, 100))
	if got2.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Errorf("Crop(большая область) = %v", got2.Bounds())
	}
}

func TestGrayscaleImage(t *testing.T) {
	got := GrayscaleImage(makeTestImage())
	// красный -> 85
	if c := rgbaAt(got, 0, 0); c != (color.RGBA{85, 85, 85, 255}) {
		t.Errorf("красный -> %v, want 85,85,85", c)
	}
	// белый -> 255
	if c := rgbaAt(got, 1, 1); c != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("белый -> %v", c)
	}
}
