package task5

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestNorm(t *testing.T) {
	cases := []struct {
		v    Vec
		want float64
	}{
		{Vec{3, 4}, 5},
		{Vec{0, 0}, 0},
		{Vec{1, 1}, math.Sqrt2},
	}
	for _, c := range cases {
		if got := c.v.Norm(); !almostEqual(got, c.want) {
			t.Errorf("Norm = %v, want %v", got, c.want)
		}
	}
}

func TestDotAdd(t *testing.T) {
	v, w := Vec{1, 2}, Vec{3, 4}
	if got := v.Dot(w); got != 11 {
		t.Errorf("Dot = %v, want 11", got)
	}
	if got := v.Add(w); got != (Vec{4, 6}) {
		t.Errorf("Add = %v", got)
	}
}

func TestNormalize(t *testing.T) {
	v := Vec{3, 4}
	n := v.Normalize()
	if !almostEqual(n.X, 0.6) || !almostEqual(n.Y, 0.8) {
		t.Errorf("Normalize = %v", n)
	}
	if !almostEqual(n.Norm(), 1) {
		t.Error("норма результата != 1")
	}
	if got := (Vec{0, 0}).Normalize(); got != (Vec{0, 0}) {
		t.Errorf("Normalize нулевого = %v", got)
	}
}

func TestAngleCos(t *testing.T) {
	cases := []struct {
		v, w Vec
		want float64
	}{
		{Vec{1, 0}, Vec{0, 1}, 0}, // перпендикулярные
		{Vec{1, 0}, Vec{1, 0}, 1}, // сонаправленные
		{Vec{1, 0}, Vec{-1, 0}, -1},
		{Vec{1, 1}, Vec{1, 0}, math.Sqrt2 / 2},
		{Vec{0, 0}, Vec{1, 0}, 0}, // нулевой вектор
	}
	for _, c := range cases {
		if got := c.v.AngleCos(c.w); !almostEqual(got, c.want) {
			t.Errorf("AngleCos = %v, want %v", got, c.want)
		}
	}
}
