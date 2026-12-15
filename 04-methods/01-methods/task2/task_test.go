package task2

import (
	"math"
	"testing"
)

func TestAbs(t *testing.T) {
	cases := []struct {
		p    Point
		want float64
	}{
		{Point{3, 4}, 5},
		{Point{0, 0}, 0},
		{Point{-3, -4}, 5},
		{Point{1, 1}, math.Sqrt2},
	}
	for _, c := range cases {
		if got := c.p.Abs(); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v.Abs() = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestAdd(t *testing.T) {
	p := Point{1, 2}
	q := Point{3, 4}
	got := p.Add(q)
	if got != (Point{4, 6}) {
		t.Errorf("Add = %v", got)
	}
	// оригиналы не изменились
	if p != (Point{1, 2}) || q != (Point{3, 4}) {
		t.Error("метод изменил оригинал")
	}
}

func TestScale(t *testing.T) {
	p := Point{1, 2}
	if got := p.Scale(2); got != (Point{2, 4}) {
		t.Errorf("Scale(2) = %v", got)
	}
	if got := p.Scale(0); got != (Point{0, 0}) {
		t.Errorf("Scale(0) = %v", got)
	}
	if p != (Point{1, 2}) {
		t.Error("Scale изменил оригинал")
	}
}

func TestIsOrigin(t *testing.T) {
	if !(Point{0, 0}).IsOrigin() {
		t.Error("{0,0}.IsOrigin() = false")
	}
	if (Point{0.1, 0}).IsOrigin() {
		t.Error("{0.1,0}.IsOrigin() = true")
	}
}
