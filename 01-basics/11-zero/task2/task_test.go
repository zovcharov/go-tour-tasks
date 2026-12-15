package task2

import "testing"

func TestEmptyString(t *testing.T) {
	s := EmptyString()
	if s != "" {
		t.Errorf("EmptyString() = %q, want \"\"", s)
	}
	if len(s) != 0 {
		t.Errorf("len(EmptyString()) = %d, want 0", len(s))
	}
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"", true},
		{"a", false},
		{" ", false},
		{"hello", false},
	}
	for _, c := range cases {
		if got := IsEmpty(c.s); got != c.want {
			t.Errorf("IsEmpty(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestLen(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"ёж", 4}, // 'ё' и 'ж' — по 2 байта в UTF-8
	}
	for _, c := range cases {
		if got := Len(c.s); got != c.want {
			t.Errorf("Len(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}
