package task3

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestDot(t *testing.T) {
	cases := []struct{ a, b Vec; want float64 }{
		{Vec{1, 2, 3}, Vec{4, 5, 6}, 32},
		{Vec{1, 0, 0}, Vec{0, 1, 0}, 0}, // ортогональные
		{Vec{0, 0, 0}, Vec{1, 2, 3}, 0},
		{Vec{2, 0, 0}, Vec{3, 0, 0}, 6},
	}
	for _, c := range cases {
		if got := Dot(c.a, c.b); !almostEqual(got, c.want) {
			t.Errorf("Dot(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestNorm(t *testing.T) {
	cases := []struct {
		a    Vec
		want float64
	}{
		{Vec{3, 4, 0}, 5},
		{Vec{0, 0, 0}, 0},
		{Vec{1, 1, 1}, math.Sqrt(3)},
		{Vec{0, 0, 2}, 2},
	}
	for _, c := range cases {
		if got := Norm(c.a); !almostEqual(got, c.want) {
			t.Errorf("Norm(%v) = %v, want %v", c.a, got, c.want)
		}
	}
}

func TestIsZero(t *testing.T) {
	cases := []struct {
		a    Vec
		want bool
	}{
		{Vec{0, 0, 0}, true},
		{Vec{0, 0, 1e-10}, false},
		{Vec{1, 0, 0}, false},
	}
	for _, c := range cases {
		if got := IsZero(c.a); got != c.want {
			t.Errorf("IsZero(%v) = %v, want %v", c.a, got, c.want)
		}
	}
}
