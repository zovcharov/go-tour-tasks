package task4

import (
	"math"
	"testing"
)

func TestSafeDiv(t *testing.T) {
	cases := []struct {
		a, b float64
		want float64
		ok   bool
	}{
		{10, 2, 5, true},
		{7, 2, 3.5, true},
		{1, 0, 0, false},
		{0, 0, 0, false},
		{-9, 3, -3, true},
		{0, 5, 0, true},
	}
	for _, c := range cases {
		got, ok := SafeDiv(c.a, c.b)
		if got != c.want || ok != c.ok {
			t.Errorf("SafeDiv(%v, %v) = (%v, %v), want (%v, %v)",
				c.a, c.b, got, ok, c.want, c.ok)
		}
	}
}

func TestSafeDivNoInf(t *testing.T) {
	// при делении на ноль не должно возвращаться Inf/NaN
	got, ok := SafeDiv(1, 0)
	if ok || math.IsInf(got, 0) || math.IsNaN(got) {
		t.Errorf("SafeDiv(1, 0) = (%v, %v), want (0, false)", got, ok)
	}
}
