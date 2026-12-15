package task3

import (
	"image"
	"reflect"
	"testing"
)

func TestPointOps(t *testing.T) {
	a := image.Pt(1, 2)
	b := image.Pt(3, 4)
	if got := AddPoints(a, b); got != image.Pt(4, 6) {
		t.Errorf("AddPoints = %v", got)
	}
	if got := SubPoints(b, a); got != image.Pt(2, 2) {
		t.Errorf("SubPoints = %v", got)
	}
	if got := ScalePoint(a, 3); got != image.Pt(3, 6) {
		t.Errorf("ScalePoint = %v", got)
	}
	if got := ScalePoint(a, 0); got != image.Pt(0, 0) {
		t.Errorf("ScalePoint(0) = %v", got)
	}
}

func TestPointEqInRect(t *testing.T) {
	if !PointEq(image.Pt(1, 1), image.Pt(1, 1)) {
		t.Error("PointEq = false")
	}
	if PointEq(image.Pt(1, 1), image.Pt(1, 2)) {
		t.Error("PointEq = true")
	}
	r := image.Rect(0, 0, 10, 10)
	if !InRect(image.Pt(5, 5), r) {
		t.Error("InRect(5,5) = false")
	}
	if InRect(image.Pt(10, 10), r) {
		t.Error("InRect(10,10) = true")
	}
}

func TestGridPoints(t *testing.T) {
	got := GridPoints(2, 2)
	want := []image.Point{
		{0, 0}, {1, 0},
		{0, 1}, {1, 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GridPoints(2,2) = %v", got)
	}
	if got := GridPoints(0, 5); len(got) != 0 {
		t.Errorf("GridPoints(0,5) = %v", got)
	}
	if got := GridPoints(3, 1); len(got) != 3 {
		t.Errorf("GridPoints(3,1) = %v", got)
	}
	// все точки внутри прямоугольника
	for _, p := range GridPoints(5, 5) {
		if !p.In(image.Rect(0, 0, 5, 5)) {
			t.Errorf("точка %v вне сетки", p)
		}
	}
}
