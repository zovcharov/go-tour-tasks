package task1

import "testing"

func TestDivMod(t *testing.T) {
	cases := []struct{ a, b, q, r int }{
		{17, 5, 3, 2},
		{10, 2, 5, 0},
		{3, 0, 0, 0},
		{-7, 3, -2, -1},
		{7, -3, -2, 1},
		{0, 9, 0, 0},
		{100, 7, 14, 2},
	}
	for _, c := range cases {
		q, r := DivMod(c.a, c.b)
		if q != c.q || r != c.r {
			t.Errorf("DivMod(%d, %d) = (%d, %d), want (%d, %d)",
				c.a, c.b, q, r, c.q, c.r)
		}
	}
}

func TestDivModIdentity(t *testing.T) {
	// a == q*b + r для всех случаев с b != 0
	for a := -20; a <= 20; a += 7 {
		for b := -9; b <= 9; b += 4 {
			if b == 0 {
				continue
			}
			q, r := DivMod(a, b)
			if q*b+r != a {
				t.Errorf("q*b+r != a для a=%d, b=%d: %d*%d+%d != %d", a, b, q, b, r, a)
			}
		}
	}
}
