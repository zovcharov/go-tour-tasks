package task3

import "testing"

func TestPopOrder(t *testing.T) {
	cases := []struct {
		items []string
		want  string
	}{
		{[]string{"a", "b", "c"}, "c;b;a;"},
		{[]string{"x"}, "x;"},
		{nil, ""},
		{[]string{}, ""},
		{[]string{"1", "2", "3", "4"}, "4;3;2;1;"},
	}
	for _, c := range cases {
		if got := PopOrder(c.items...); got != c.want {
			t.Errorf("PopOrder(%v) = %q, want %q", c.items, got, c.want)
		}
	}
}
