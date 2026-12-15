package task1

import (
	"math"
	"testing"
)

func TestAdd32(t *testing.T) {
	cases := []struct{ a, b, want int32 }{
		{1, 2, 3},
		{0, 0, 0},
		{-5, 5, 0},
		{math.MaxInt32, 1, math.MinInt32},
		{math.MinInt32, -1, math.MaxInt32},
		{math.MaxInt32, math.MaxInt32, -2},
	}
	for _, c := range cases {
		if got := Add32(c.a, c.b); got != c.want {
			t.Errorf("Add32(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestAddOverflows32(t *testing.T) {
	cases := []struct {
		a, b int32
		want bool
	}{
		{1, 2, false},
		{math.MaxInt32, 1, true},
		{math.MaxInt32, 0, false},
		{math.MinInt32, -1, true},
		{math.MinInt32, 0, false},
		{math.MaxInt32, math.MaxInt32, true},
		{math.MinInt32, math.MinInt32, true},
		{100, -100, false},
		{-100, 50, false},
	}
	for _, c := range cases {
		if got := AddOverflows32(c.a, c.b); got != c.want {
			t.Errorf("AddOverflows32(%d, %d) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
