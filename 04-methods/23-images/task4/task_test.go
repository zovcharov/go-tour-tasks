package task4

import (
	"image/color"
	"testing"
)

func TestMakeRGBA(t *testing.T) {
	c := MakeRGBA(255, 128, 0, 255)
	want := color.RGBA{255, 128, 0, 255}
	if c != want {
		t.Errorf("MakeRGBA = %v", c)
	}
}

func TestRGBAValues(t *testing.T) {
	c := color.RGBA{255, 0, 128, 255}
	r, g, b, a := RGBAValues(c)
	if r != 0xffff || g != 0 || b != 0x8080 || a != 0xffff {
		t.Errorf("RGBAValues = (%d, %d, %d, %d)", r, g, b, a)
	}
}

func TestMixColors(t *testing.T) {
	a := color.RGBA{0, 0, 0, 255}
	b := color.RGBA{255, 255, 255, 255}
	got := MixColors(a, b)
	want := color.RGBA{127, 127, 127, 255}
	if got != want {
		t.Errorf("MixColors = %v, want %v", got, want)
	}
	// смешивание цвета с собой — тот же цвет
	c := color.RGBA{10, 20, 30, 255}
	if got := MixColors(c, c); got != c {
		t.Errorf("MixColors(c, c) = %v", got)
	}
}

func TestGrayscale(t *testing.T) {
	cases := []struct {
		c    color.RGBA
		want uint8
	}{
		{color.RGBA{255, 255, 255, 255}, 255},
		{color.RGBA{0, 0, 0, 255}, 0},
		{color.RGBA{255, 0, 0, 255}, 85},
		{color.RGBA{30, 60, 90, 255}, 60},
	}
	for _, c := range cases {
		if got := Grayscale(c.c); got != c.want {
			t.Errorf("Grayscale(%v) = %d", c.c, got)
		}
	}
}

func TestInvert(t *testing.T) {
	c := color.RGBA{10, 128, 255, 200}
	got := Invert(c)
	want := color.RGBA{245, 127, 0, 200}
	if got != want {
		t.Errorf("Invert = %v, want %v", got, want)
	}
	// двойная инверсия — исходный цвет
	if got := Invert(Invert(c)); got != c {
		t.Errorf("Invert(Invert) = %v", got)
	}
}

func TestIsOpaque(t *testing.T) {
	if !IsOpaque(color.RGBA{1, 2, 3, 255}) {
		t.Error("IsOpaque(255) = false")
	}
	if IsOpaque(color.RGBA{1, 2, 3, 254}) {
		t.Error("IsOpaque(254) = true")
	}
}
