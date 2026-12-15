package task2

import "testing"

func TestSwap(t *testing.T) {
	cases := []struct{ a, b, wantA, wantB int }{
		{1, 2, 2, 1},
		{0, 0, 0, 0},
		{-5, 7, 7, -5},
		{100, -100, -100, 100},
	}
	for _, c := range cases {
		a, b := c.a, c.b
		Swap(&a, &b)
		if a != c.wantA || b != c.wantB {
			t.Errorf("Swap(&%d, &%d) дал (%d, %d), want (%d, %d)",
				c.a, c.b, a, b, c.wantA, c.wantB)
		}
	}
}

func TestSwapNil(t *testing.T) {
	x := 5
	Swap(nil, &x)
	Swap(&x, nil)
	Swap(nil, nil)
	if x != 5 {
		t.Errorf("x изменился при Swap с nil: %d", x)
	}
}

func TestSwapSamePointer(t *testing.T) {
	x := 42
	Swap(&x, &x)
	if x != 42 {
		t.Errorf("Swap(&x, &x) изменил x: %d", x)
	}
}
