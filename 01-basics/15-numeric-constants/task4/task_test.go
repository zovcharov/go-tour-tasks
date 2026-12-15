package task4

import "testing"

func TestLowByte(t *testing.T) {
	cases := []struct{ x, want int }{
		{0x1234, 0x34},
		{0, 0},
		{0xFF, 255},
		{0x100, 0},
		{-1, 255},
		{0xABCD, 0xCD},
	}
	for _, c := range cases {
		if got := LowByte(c.x); got != c.want {
			t.Errorf("LowByte(%#x) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestHighNibble(t *testing.T) {
	cases := []struct{ x, want int }{
		{0xAB, 0xA},
		{0xF0, 0xF},
		{0x0F, 0},
		{0x123, 0x2},
	}
	for _, c := range cases {
		if got := HighNibble(c.x); got != c.want {
			t.Errorf("HighNibble(%#x) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestLowNibble(t *testing.T) {
	cases := []struct{ x, want int }{
		{0xAB, 0xB},
		{0xF0, 0},
		{0x0F, 0xF},
		{0x123, 3},
	}
	for _, c := range cases {
		if got := LowNibble(c.x); got != c.want {
			t.Errorf("LowNibble(%#x) = %d, want %d", c.x, got, c.want)
		}
	}
}
