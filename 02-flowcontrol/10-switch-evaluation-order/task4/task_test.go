package task4

import "testing"

func TestComplexity(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "empty"},
		{-5, "constant"}, // модуль 5
		{1, "constant"},
		{10, "constant"},
		{11, "logarithmic"},
		{1000, "logarithmic"},
		{1001, "linear"},
		{100000, "linear"},
		{100001, "expensive"},
		{-100001, "expensive"},
	}
	for _, c := range cases {
		if got := Complexity(c.n); got != c.want {
			t.Errorf("Complexity(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
