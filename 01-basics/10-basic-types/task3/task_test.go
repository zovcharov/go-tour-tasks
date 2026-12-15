package task3

import (
	"math"
	"testing"
)

func TestDivFloat(t *testing.T) {
	if got := DivFloat(10, 2); got != 5 {
		t.Errorf("DivFloat(10, 2) = %v, want 5", got)
	}
	if got := DivFloat(-9, 3); got != -3 {
		t.Errorf("DivFloat(-9, 3) = %v, want -3", got)
	}
	if got := DivFloat(1, 0); !math.IsInf(got, 1) {
		t.Errorf("DivFloat(1, 0) = %v, want +Inf", got)
	}
	if got := DivFloat(-1, 0); !math.IsInf(got, -1) {
		t.Errorf("DivFloat(-1, 0) = %v, want -Inf", got)
	}
	if got := DivFloat(0, 0); !math.IsNaN(got) {
		t.Errorf("DivFloat(0, 0) = %v, want NaN", got)
	}
}

func TestIsSpecial(t *testing.T) {
	cases := []struct {
		f    float64
		want bool
	}{
		{1.5, false},
		{0, false},
		{-1e300, false},
		{math.Inf(1), true},
		{math.Inf(-1), true},
		{math.NaN(), true},
	}
	for _, c := range cases {
		if got := IsSpecial(c.f); got != c.want {
			t.Errorf("IsSpecial(%v) = %v, want %v", c.f, got, c.want)
		}
	}
}
