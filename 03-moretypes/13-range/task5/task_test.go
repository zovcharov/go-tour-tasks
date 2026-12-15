package task5

import "testing"

func TestVowelCount(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"hello", 2},
		{"AEIOU", 5},
		{"xyz", 0},
		{"", 0},
		{"Go is awesome", 5},
	}
	for _, c := range cases {
		if got := VowelCount(c.s); got != c.want {
			t.Errorf("VowelCount(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestDigitCount(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"abc123", 3},
		{"2024-01-15", 8},
		{"no digits", 0},
		{"", 0},
	}
	for _, c := range cases {
		if got := DigitCount(c.s); got != c.want {
			t.Errorf("DigitCount(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestWordCount(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"one two three", 3},
		{"", 0},
		{"   ", 0},
		{"single", 1},
		{"  many   spaces  here ", 3},
	}
	for _, c := range cases {
		if got := WordCount(c.s); got != c.want {
			t.Errorf("WordCount(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestLongestWord(t *testing.T) {
	cases := []struct {
		s    string
		want string
	}{
		{"one two three", "three"},
		{"", ""},
		{"ab cd ef", "ab"}, // первое при равенстве
		{"a bb cc ddd", "ddd"},
		{"  x  ", "x"},
	}
	for _, c := range cases {
		if got := LongestWord(c.s); got != c.want {
			t.Errorf("LongestWord(%q) = %q, want %q", c.s, got, c.want)
		}
	}
}
