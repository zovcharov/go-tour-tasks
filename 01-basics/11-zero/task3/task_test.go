package task3

import (
	"math"
	"testing"
)

func TestIsZeroInt(t *testing.T) {
	cases := []struct {
		x    int
		want bool
	}{
		{0, true},
		{1, false},
		{-1, false},
		{100, false},
	}
	for _, c := range cases {
		if got := IsZeroInt(c.x); got != c.want {
			t.Errorf("IsZeroInt(%d) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestIsZeroString(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"", true},
		{" ", false},
		{"0", false},
	}
	for _, c := range cases {
		if got := IsZeroString(c.s); got != c.want {
			t.Errorf("IsZeroString(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsZeroFloat(t *testing.T) {
	cases := []struct {
		f    float64
		want bool
	}{
		{0, true},
		{math.Copysign(0, -1), true}, // -0.0
		{1e-300, false},
		{-1e-300, false},
		{math.NaN(), false},
		{math.Inf(1), false},
	}
	for _, c := range cases {
		if got := IsZeroFloat(c.f); got != c.want {
			t.Errorf("IsZeroFloat(%v) = %v, want %v", c.f, got, c.want)
		}
	}
}
