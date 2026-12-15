package task3

import (
	"strings"
	"testing"
)

func TestToUpper(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "HELLO"},
		{"Hello World", "HELLO WORLD"},
		{"", ""},
		{"123", "123"},
	}
	for _, c := range cases {
		if got := ToUpper(strings.NewReader(c.in)); got != c.want {
			t.Errorf("ToUpper(%q) = %q", c.in, got)
		}
	}
}

func TestReverse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abc", "cba"},
		{"", ""},
		{"a", "a"},
		{"hello world", "dlrow olleh"},
	}
	for _, c := range cases {
		if got := Reverse(strings.NewReader(c.in)); got != c.want {
			t.Errorf("Reverse(%q) = %q", c.in, got)
		}
	}
}

func TestCountWords(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"one two three", 3},
		{"", 0},
		{"  many   spaces ", 2},
		{"single", 1},
	}
	for _, c := range cases {
		if got := CountWords(strings.NewReader(c.in)); got != c.want {
			t.Errorf("CountWords(%q) = %d", c.in, got)
		}
	}
}

func TestWordFreq(t *testing.T) {
	got := WordFreq(strings.NewReader("go go gophers go"))
	if got["go"] != 3 || got["gophers"] != 1 {
		t.Errorf("WordFreq = %v", got)
	}
	if got := WordFreq(strings.NewReader("")); len(got) != 0 {
		t.Errorf("WordFreq(пустой) = %v", got)
	}
}
