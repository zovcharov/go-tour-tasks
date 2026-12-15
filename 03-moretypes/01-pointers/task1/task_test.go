package task1

import "testing"

func TestDouble(t *testing.T) {
	cases := []struct{ in, want int }{
		{5, 10},
		{0, 0},
		{-3, -6},
		{100, 200},
	}
	for _, c := range cases {
		x := c.in
		Double(&x)
		if x != c.want {
			t.Errorf("Double(&%d) дал %d, want %d", c.in, x, c.want)
		}
	}
}

func TestDoubleNil(t *testing.T) {
	// не должно паниковать
	Double(nil)
}

func TestDoubleCallerUnaffected(t *testing.T) {
	x := 7
	y := x
	Double(&y)
	if x != 7 {
		t.Errorf("исходная переменная изменилась: x = %d", x)
	}
	if y != 14 {
		t.Errorf("y = %d, want 14", y)
	}
}
