package task1

import (
	"strings"
	"testing"
)

func TestReadAll(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"hello, world", "hello, world"},
		{"", ""},
		{"a", "a"},
		{"много байт юникода", "много байт юникода"},
	}
	for _, c := range cases {
		if got := ReadAll(strings.NewReader(c.in)); got != c.want {
			t.Errorf("ReadAll(%q) = %q", c.in, got)
		}
	}
}

func TestCountBytes(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"hello", 5},
		{"", 0},
		{"ёж", 4}, // 2 руны по 2 байта
	}
	for _, c := range cases {
		if got := CountBytes(strings.NewReader(c.in)); got != c.want {
			t.Errorf("CountBytes(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestFirstN(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{5, "hello"},
		{0, ""},
		{12, "hello, world"},
		{100, "hello, world"}, // больше, чем есть
		{1, "h"},
	}
	for _, c := range cases {
		if got := FirstN(strings.NewReader("hello, world"), c.n); got != c.want {
			t.Errorf("FirstN(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
