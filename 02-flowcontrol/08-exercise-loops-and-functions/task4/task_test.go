package task4

import "testing"

func TestDivisors(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, ""},
		{-5, ""},
		{1, "1"},
		{2, "1, 2"},
		{7, "1, 7"},
		{12, "1, 2, 3, 4, 6, 12"},
		{16, "1, 2, 4, 8, 16"},
		{36, "1, 2, 3, 4, 6, 9, 12, 18, 36"},
	}
	for _, c := range cases {
		if got := Divisors(c.n); got != c.want {
			t.Errorf("Divisors(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
