package task2

import "testing"

func TestCompute(t *testing.T) {
	cases := []struct {
		a, b   int
		result int
	}{
		{1, 2, 3},
		{0, 0, 0},
		{-5, 5, 0},
		{100, 200, 300},
	}
	for _, c := range cases {
		result, log := Compute(c.a, c.b)
		if result != c.result {
			t.Errorf("Compute(%d, %d) result = %d, want %d", c.a, c.b, result, c.result)
		}
		if log != "start;end;" {
			t.Errorf("Compute(%d, %d) log = %q, want %q", c.a, c.b, log, "start;end;")
		}
	}
}
