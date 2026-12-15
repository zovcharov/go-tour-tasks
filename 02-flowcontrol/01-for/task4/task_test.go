package task4

import "testing"

func TestCountdown(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{3, "3, 2, 1, go!"},
		{1, "1, go!"},
		{0, "go!"},
		{-5, "go!"},
		{5, "5, 4, 3, 2, 1, go!"},
	}
	for _, c := range cases {
		if got := Countdown(c.n); got != c.want {
			t.Errorf("Countdown(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
