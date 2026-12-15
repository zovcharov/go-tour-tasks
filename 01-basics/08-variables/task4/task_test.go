package task4

import "testing"

func TestSwap(t *testing.T) {
	cases := []struct{ a, b, x, y int }{
		{1, 2, 2, 1},
		{0, 0, 0, 0},
		{-5, 7, 7, -5},
		{100, -100, -100, 100},
	}
	for _, c := range cases {
		x, y := Swap(c.a, c.b)
		if x != c.x || y != c.y {
			t.Errorf("Swap(%d, %d) = (%d, %d), want (%d, %d)", c.a, c.b, x, y, c.x, c.y)
		}
	}
}

func TestSwapTwice(t *testing.T) {
	// двойной обмен возвращает исходные значения
	x, y := Swap(42, -17)
	a, b := Swap(x, y)
	if a != 42 || b != -17 {
		t.Errorf("двойной Swap: получили (%d, %d), want (42, -17)", a, b)
	}
}
