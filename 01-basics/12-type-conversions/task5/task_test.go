package task5

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestIntPart(t *testing.T) {
	cases := []struct {
		f    float64
		want int
	}{
		{2.9, 2},
		{2.1, 2},
		{-2.9, -2},
		{0, 0},
		{0.999, 0},
		{-0.999, 0},
		{100.5, 100},
	}
	for _, c := range cases {
		if got := IntPart(c.f); got != c.want {
			t.Errorf("IntPart(%v) = %d, want %d", c.f, got, c.want)
		}
	}
}

func TestRoundHalf(t *testing.T) {
	cases := []struct {
		f    float64
		want int
	}{
		{2.4, 2},
		{2.5, 3},
		{2.6, 3},
		{-2.4, -2},
		{-2.5, -3},
		{-2.6, -3},
		{0, 0},
		{0.5, 1},
		{-0.5, -1},
	}
	for _, c := range cases {
		if got := RoundHalf(c.f); got != c.want {
			t.Errorf("RoundHalf(%v) = %d, want %d", c.f, got, c.want)
		}
	}
}

func TestFracPart(t *testing.T) {
	cases := []struct {
		f    float64
		want float64
	}{
		{2.25, 0.25},
		{-2.25, -0.25},
		{0, 0},
		{3, 0},
		{0.75, 0.75},
	}
	for _, c := range cases {
		if got := FracPart(c.f); !almostEqual(got, c.want) {
			t.Errorf("FracPart(%v) = %v, want %v", c.f, got, c.want)
		}
	}
}
