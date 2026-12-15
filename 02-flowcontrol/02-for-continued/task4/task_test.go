package task4

import "testing"

func TestReverse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abc", "cba"},
		{"", ""},
		{"a", "a"},
		{"go123", "321og"},
		{"ab", "ba"},
		{"hello world", "dlrow olleh"},
	}
	for _, c := range cases {
		if got := Reverse(c.in); got != c.want {
			t.Errorf("Reverse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestReverseTwice(t *testing.T) {
	for _, s := range []string{"", "a", "abcdef", "racecar"} {
		if got := Reverse(Reverse(s)); got != s {
			t.Errorf("Reverse(Reverse(%q)) = %q", s, got)
		}
	}
}
