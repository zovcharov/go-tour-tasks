package task3

import "testing"

func TestString(t *testing.T) {
	cases := []struct {
		v    Version
		want string
	}{
		{Version{1, 2, 3}, "1.2.3"},
		{Version{0, 0, 0}, "0.0.0"},
		{Version{10, 20, 30}, "10.20.30"},
	}
	for _, c := range cases {
		if got := c.v.String(); got != c.want {
			t.Errorf("String() = %q", got)
		}
	}
}

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b Version
		want int
	}{
		{Version{1, 0, 0}, Version{1, 0, 0}, 0},
		{Version{2, 0, 0}, Version{1, 9, 9}, 1},
		{Version{1, 9, 9}, Version{2, 0, 0}, -1},
		{Version{1, 2, 0}, Version{1, 1, 9}, 1},
		{Version{1, 2, 3}, Version{1, 2, 4}, -1},
		{Version{0, 0, 1}, Version{0, 0, 1}, 0},
	}
	for _, c := range cases {
		if got := c.a.Compare(c.b); got != c.want {
			t.Errorf("%v.Compare(%v) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestIsCompatible(t *testing.T) {
	cases := []struct {
		v, other Version
		want     bool
	}{
		{Version{1, 2, 0}, Version{1, 0, 0}, true},
		{Version{1, 0, 0}, Version{1, 2, 0}, false},
		{Version{2, 0, 0}, Version{1, 0, 0}, false}, // другая major
		{Version{1, 0, 0}, Version{1, 0, 0}, true},
	}
	for _, c := range cases {
		if got := c.v.IsCompatible(c.other); got != c.want {
			t.Errorf("%v.IsCompatible(%v) = %v", c.v, c.other, got)
		}
	}
}

func TestParseVersion(t *testing.T) {
	cases := []struct {
		s    string
		want Version
		ok   bool
	}{
		{"1.2.3", Version{1, 2, 3}, true},
		{"0.0.0", Version{0, 0, 0}, true},
		{"10.20.30", Version{10, 20, 30}, true},
		{"1.2", Version{}, false},
		{"1.2.3.4", Version{}, false},
		{"a.b.c", Version{}, false},
		{"-1.2.3", Version{}, false},
		{"", Version{}, false},
	}
	for _, c := range cases {
		got, ok := ParseVersion(c.s)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseVersion(%q) = (%v, %v), want (%v, %v)", c.s, got, ok, c.want, c.ok)
		}
	}
}
