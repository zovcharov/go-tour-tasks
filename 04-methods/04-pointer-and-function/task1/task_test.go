package task1

import (
	"math"
	"testing"
)

func TestScaleBoth(t *testing.T) {
	p1 := Point{1, 2}
	ScaleFunc(&p1, 3)
	p2 := Point{1, 2}
	p2.Scale(3)
	if p1 != (Point{3, 6}) {
		t.Errorf("ScaleFunc: %v", p1)
	}
	if p2 != (Point{3, 6}) {
		t.Errorf("Scale: %v", p2)
	}
	if p1 != p2 {
		t.Error("функция и метод дали разный результат")
	}
}

func TestNormBoth(t *testing.T) {
	cases := []Point{{3, 4}, {0, 0}, {1, 1}, {-3, -4}}
	for _, p := range cases {
		fromFunc := NormFunc(p)
		fromMethod := p.Norm()
		want := math.Sqrt(p.X*p.X + p.Y*p.Y)
		if fromFunc != want {
			t.Errorf("NormFunc(%v) = %v, want %v", p, fromFunc, want)
		}
		if fromMethod != want {
			t.Errorf("(%v).Norm() = %v, want %v", p, fromMethod, want)
		}
	}
}
