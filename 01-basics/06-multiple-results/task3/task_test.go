package task3

import "testing"

func TestSplit2(t *testing.T) {
	cases := []struct{ in, a, b string }{
		{"abcd", "ab", "cd"},
		{"abc", "a", "bc"},
		{"a", "", "a"},
		{"", "", ""},
		{"123456", "123", "456"},
	}
	for _, c := range cases {
		a, b := Split2(c.in)
		if a != c.a || b != c.b {
			t.Errorf("Split2(%q) = (%q, %q), want (%q, %q)", c.in, a, b, c.a, c.b)
		}
	}
}

func TestSplit2Rejoin(t *testing.T) {
	for _, s := range []string{"", "x", "hello", "golang"} {
		a, b := Split2(s)
		if a+b != s {
			t.Errorf("Split2(%q): %q + %q != %q", s, a, b, s)
		}
	}
}
