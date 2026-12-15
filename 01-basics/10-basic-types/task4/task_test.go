package task4

import "testing"

func TestXor(t *testing.T) {
	cases := []struct{ a, b, want bool }{
		{false, false, false},
		{false, true, true},
		{true, false, true},
		{true, true, false},
	}
	for _, c := range cases {
		if got := Xor(c.a, c.b); got != c.want {
			t.Errorf("Xor(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestNand(t *testing.T) {
	cases := []struct{ a, b, want bool }{
		{false, false, true},
		{false, true, true},
		{true, false, true},
		{true, true, false},
	}
	for _, c := range cases {
		if got := Nand(c.a, c.b); got != c.want {
			t.Errorf("Nand(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestImplication(t *testing.T) {
	cases := []struct{ a, b, want bool }{
		{false, false, true},
		{false, true, true},
		{true, false, false},
		{true, true, true},
	}
	for _, c := range cases {
		if got := Implication(c.a, c.b); got != c.want {
			t.Errorf("Implication(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
