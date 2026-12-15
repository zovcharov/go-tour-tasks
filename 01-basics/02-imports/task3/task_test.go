package task3

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"  Hello World  ", "hello world"},
		{"GO", "go"},
		{"", ""},
		{"   ", ""},
		{"\tMixed\tCase\n", "mixed\tcase"},
		{"already lower", "already lower"},
		{" ЁЛКА ", "ёлка"},
	}
	for _, c := range cases {
		if got := Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
