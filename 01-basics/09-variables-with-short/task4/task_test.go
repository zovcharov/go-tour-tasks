package task4

import "testing"

func TestTrianglePerimeter(t *testing.T) {
	cases := []struct {
		a, b, c float64
		perim   float64
		valid   bool
	}{
		{3, 4, 5, 12, true},
		{1, 1, 1, 3, true},
		{1, 2, 3, 6, false},  // 3 == 1+2, вырожденный
		{1, 2, 10, 13, false},
		{0, 1, 1, 2, false},  // нулевая сторона
		{-1, 2, 2, 3, false}, // отрицательная сторона
	}
	for _, c := range cases {
		perim, valid := TrianglePerimeter(c.a, c.b, c.c)
		if perim != c.perim || valid != c.valid {
			t.Errorf("TrianglePerimeter(%v, %v, %v) = (%v, %v), want (%v, %v)",
				c.a, c.b, c.c, perim, valid, c.perim, c.valid)
		}
	}
}
