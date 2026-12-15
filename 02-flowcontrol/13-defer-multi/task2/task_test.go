package task2

import "testing"

func TestDeferredCountdown(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{3, "321"},
		{1, "1"},
		{0, ""},
		{-5, ""},
		{5, "54321"},
		{12, "121110987654321"},
	}
	for _, c := range cases {
		if got := DeferredCountdown(c.n); got != c.want {
			t.Errorf("DeferredCountdown(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
