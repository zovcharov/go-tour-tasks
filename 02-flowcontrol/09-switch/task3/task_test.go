package task3

import "testing"

func TestCalc(t *testing.T) {
	cases := []struct {
		op   string
		a, b float64
		want float64
		ok   bool
	}{
		{"+", 2, 3, 5, true},
		{"-", 2, 3, -1, true},
		{"*", 2, 3, 6, true},
		{"/", 6, 3, 2, true},
		{"/", 1, 0, 0, false},
		{"%", 5, 2, 0, false},
		{"", 1, 1, 0, false},
		{"+", 0, 0, 0, true},
	}
	for _, c := range cases {
		got, ok := Calc(c.op, c.a, c.b)
		if got != c.want || ok != c.ok {
			t.Errorf("Calc(%q, %v, %v) = (%v, %v), want (%v, %v)",
				c.op, c.a, c.b, got, ok, c.want, c.ok)
		}
	}
}
