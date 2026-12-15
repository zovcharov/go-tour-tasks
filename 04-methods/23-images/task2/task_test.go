package task2

import (
	"image"
	"testing"
)

func TestIntersect(t *testing.T) {
	a := image.Rect(0, 0, 10, 10)
	b := image.Rect(5, 5, 15, 15)
	got := Intersect(a, b)
	want := image.Rect(5, 5, 10, 10)
	if got != want {
		t.Errorf("Intersect = %v, want %v", got, want)
	}
	// не пересекаются
	c := image.Rect(20, 20, 30, 30)
	if got := Intersect(a, c); !got.Empty() {
		t.Errorf("Intersect(непересекающиеся) = %v", got)
	}
}

func TestUnion(t *testing.T) {
	a := image.Rect(0, 0, 10, 10)
	b := image.Rect(5, 5, 15, 15)
	got := Union(a, b)
	want := image.Rect(0, 0, 15, 15)
	if got != want {
		t.Errorf("Union = %v, want %v", got, want)
	}
}

func TestIntersects(t *testing.T) {
	a := image.Rect(0, 0, 10, 10)
	cases := []struct {
		b    image.Rectangle
		want bool
	}{
		{image.Rect(5, 5, 15, 15), true},
		{image.Rect(20, 20, 30, 30), false},
		{image.Rect(9, 9, 11, 11), true},
		{image.Rect(10, 10, 20, 20), false}, // касаются углом — не пересекаются
	}
	for _, c := range cases {
		if got := Intersects(a, c.b); got != c.want {
			t.Errorf("Intersects(%v) = %v", c.b, got)
		}
	}
}

func TestInsetTranslate(t *testing.T) {
	r := image.Rect(0, 0, 10, 10)
	if got := Inset(r, 2); got != image.Rect(2, 2, 8, 8) {
		t.Errorf("Inset = %v", got)
	}
	if got := Translate(r, 5, -3); got != image.Rect(5, -3, 15, 7) {
		t.Errorf("Translate = %v", got)
	}
}

func TestCanonical(t *testing.T) {
	inverted := image.Rectangle{Min: image.Pt(10, 10), Max: image.Pt(0, 0)}
	got := Canonical(inverted)
	want := image.Rect(0, 0, 10, 10)
	if got != want {
		t.Errorf("Canonical = %v, want %v", got, want)
	}
}
