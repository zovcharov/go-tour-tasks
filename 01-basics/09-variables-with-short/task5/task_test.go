package task5

import "testing"

func TestBoxProps(t *testing.T) {
	cases := []struct{ w, h, d, vol, surf float64 }{
		{1, 1, 1, 1, 6},
		{2, 3, 4, 24, 52},
		{0, 5, 5, 0, 50},
		{1.5, 2, 2, 6, 20},
	}
	for _, c := range cases {
		vol, surf := BoxProps(c.w, c.h, c.d)
		if vol != c.vol || surf != c.surf {
			t.Errorf("BoxProps(%v, %v, %v) = (%v, %v), want (%v, %v)",
				c.w, c.h, c.d, vol, surf, c.vol, c.surf)
		}
	}
}
