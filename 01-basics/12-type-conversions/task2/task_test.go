package task2

import "testing"

func TestRuneToString(t *testing.T) {
	cases := []struct {
		r    rune
		want string
	}{
		{'A', "A"},
		{'ё', "ё"},
		{'日', "日"},
		{0, "\x00"},
	}
	for _, c := range cases {
		if got := RuneToString(c.r); got != c.want {
			t.Errorf("RuneToString(%d) = %q, want %q", c.r, got, c.want)
		}
	}
}

func TestStringToRune(t *testing.T) {
	cases := []struct {
		s    string
		want rune
	}{
		{"A", 'A'},
		{"ёж", 'ё'},
		{"", 0},
		{"П", 'П'},
	}
	for _, c := range cases {
		if got := StringToRune(c.s); got != c.want {
			t.Errorf("StringToRune(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, r := range []rune{'a', 'Я', '€', '𐍈'} {
		if got := StringToRune(RuneToString(r)); got != r {
			t.Errorf("round trip для %q: получили %q", r, got)
		}
	}
}
