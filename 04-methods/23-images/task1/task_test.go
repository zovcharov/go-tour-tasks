package task1

import (
	"image"
	"testing"
)

func TestNewRect(t *testing.T) {
	r := NewRect(0, 0, 10, 20)
	want := image.Rect(0, 0, 10, 20)
	if r != want {
		t.Errorf("NewRect = %v, want %v", r, want)
	}
	r2 := NewRect(5, 5, 15, 25)
	if r2.Min != (image.Point{5, 5}) || r2.Max != (image.Point{15, 25}) {
		t.Errorf("NewRect = %v", r2)
	}
}

func TestSizeArea(t *testing.T) {
	r := image.Rect(0, 0, 10, 20)
	w, h := Size(r)
	if w != 10 || h != 20 {
		t.Errorf("Size = (%d, %d)", w, h)
	}
	if got := Area(r); got != 200 {
		t.Errorf("Area = %d", got)
	}
	shifted := image.Rect(5, 5, 15, 25)
	if got := Area(shifted); got != 100 {
		t.Errorf("Area(shifted) = %d", got)
	}
}

func TestIsEmpty(t *testing.T) {
	if !IsEmpty(image.Rect(0, 0, 0, 0)) {
		t.Error("IsEmpty(0,0,0,0) = false")
	}
	if !IsEmpty(image.Rect(10, 10, 5, 5)) {
		t.Error("IsEmpty(инвертированный) = false")
	}
	if IsEmpty(image.Rect(0, 0, 1, 1)) {
		t.Error("IsEmpty(1x1) = true")
	}
}

func TestContains(t *testing.T) {
	r := image.Rect(0, 0, 10, 10)
	cases := []struct {
		x, y int
		want bool
	}{
		{0, 0, true},
		{5, 5, true},
		{9, 9, true},
		{10, 10, false}, // Max не входит
		{-1, 5, false},
		{5, 10, false},
	}
	for _, c := range cases {
		if got := Contains(r, c.x, c.y); got != c.want {
			t.Errorf("Contains(%d, %d) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}
