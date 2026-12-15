package task1

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestAreas(t *testing.T) {
	if got := (Circle{R: 1}).Area(); !almostEqual(got, math.Pi) {
		t.Errorf("Circle.Area = %v", got)
	}
	if got := (Rect{W: 3, H: 4}).Area(); got != 12 {
		t.Errorf("Rect.Area = %v", got)
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{Circle{R: 1}, Rect{W: 2, H: 3}}
	if got := TotalArea(shapes); !almostEqual(got, math.Pi+6) {
		t.Errorf("TotalArea = %v", got)
	}
	if got := TotalArea(nil); got != 0 {
		t.Errorf("TotalArea(nil) = %v", got)
	}
}

func TestLargest(t *testing.T) {
	c := Circle{R: 10}
	r := Rect{W: 2, H: 2}
	shapes := []Shape{c, r}
	got := Largest(shapes)
	if got != Shape(c) {
		t.Errorf("Largest = %v", got)
	}
	if Largest(nil) != nil {
		t.Error("Largest(nil) != nil")
	}
}

func TestCountByArea(t *testing.T) {
	shapes := []Shape{Circle{R: 1}, Rect{W: 2, H: 3}, Rect{W: 10, H: 10}}
	if got := CountByArea(shapes, 5); got != 2 {
		t.Errorf("CountByArea(5) = %d, want 2", got)
	}
	if got := CountByArea(shapes, 1000); got != 0 {
		t.Errorf("CountByArea(1000) = %d", got)
	}
	if got := CountByArea(nil, 0); got != 0 {
		t.Errorf("CountByArea(nil) = %d", got)
	}
}
