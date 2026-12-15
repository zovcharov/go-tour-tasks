package task3

import "testing"

func TestRuneCount(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"hello", 5},
		{"", 0},
		{"ёж", 2},
		{"日本語", 3},
		{"aёб", 3},
		{"🙂🙃", 2},
	}
	for _, c := range cases {
		if got := RuneCount(c.s); got != c.want {
			t.Errorf("RuneCount(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestFirstRune(t *testing.T) {
	cases := []struct {
		s    string
		want rune
	}{
		{"hello", 'h'},
		{"", 0},
		{"ёж", 'ё'},
		{"日本", '日'},
	}
	for _, c := range cases {
		if got := FirstRune(c.s); got != c.want {
			t.Errorf("FirstRune(%q) = %q, want %q", c.s, got, c.want)
		}
	}
}

func TestHasRune(t *testing.T) {
	cases := []struct {
		s    string
		r    rune
		want bool
	}{
		{"hello", 'e', true},
		{"hello", 'z', false},
		{"ёж", 'ж', true},
		{"", 'a', false},
		{"日本語", '本', true},
	}
	for _, c := range cases {
		if got := HasRune(c.s, c.r); got != c.want {
			t.Errorf("HasRune(%q, %q) = %v, want %v", c.s, c.r, got, c.want)
		}
	}
}
