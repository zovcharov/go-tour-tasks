package task4

import "testing"

func TestTriangleKind(t *testing.T) {
	cases := []struct {
		a, b, c float64
		want    string
	}{
		{3, 3, 3, "equilateral"},
		{3, 3, 5, "isosceles"},
		{5, 3, 3, "isosceles"},
		{3, 5, 3, "isosceles"},
		{3, 4, 5, "scalene"},
		{0, 3, 3, "invalid"},
		{-1, 3, 3, "invalid"},
		{1, 2, 3, "invalid"}, // вырожденный
		{1, 2, 10, "invalid"},
		{1, 1, 2, "invalid"},
	}
	for _, c := range cases {
		if got := TriangleKind(c.a, c.b, c.c); got != c.want {
			t.Errorf("TriangleKind(%v, %v, %v) = %q, want %q", c.a, c.b, c.c, got, c.want)
		}
	}
}
