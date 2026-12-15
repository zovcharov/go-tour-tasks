package task2

import "testing"

func TestFirstByte(t *testing.T) {
	cases := []struct {
		s    string
		want byte
	}{
		{"abc", 'a'},
		{"", 0},
		{"ёж", 209}, // 0xD1 — первый байт 'ё' в UTF-8
		{"Z", 'Z'},
	}
	for _, c := range cases {
		if got := FirstByte(c.s); got != c.want {
			t.Errorf("FirstByte(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestFirstRune(t *testing.T) {
	cases := []struct {
		s    string
		want rune
	}{
		{"abc", 'a'},
		{"", 0},
		{"ёж", 'ё'},
		{"Привет", 'П'},
		{"日本語", '日'},
	}
	for _, c := range cases {
		if got := FirstRune(c.s); got != c.want {
			t.Errorf("FirstRune(%q) = %d (%q), want %d (%q)", c.s, got, got, c.want, c.want)
		}
	}
}
