package task1

import "testing"

func TestNumberType(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{5, "positive"},
		{1000000, "positive"},
		{-5, "negative"},
		{-1000000, "negative"},
		{0, "zero"},
		{1, "positive"},
		{-1, "negative"},
	}
	for _, c := range cases {
		if got := NumberType(c.n); got != c.want {
			t.Errorf("NumberType(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
