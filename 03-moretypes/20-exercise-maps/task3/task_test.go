package task3

import (
	"reflect"
	"testing"
)

func TestWordLengths(t *testing.T) {
	cases := []struct {
		s    string
		want map[int]int
	}{
		{"a bb cc dddd", map[int]int{1: 1, 2: 2, 4: 1}},
		{"", map[int]int{}},
		{"same same", map[int]int{4: 2}},
	}
	for _, c := range cases {
		got := WordLengths(c.s)
		if len(got) != len(c.want) {
			t.Errorf("WordLengths(%q) = %v, want %v", c.s, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("WordLengths(%q)[%d] = %d, want %d", c.s, k, got[k], v)
			}
		}
	}
}

func TestUniqueWords(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"a b a c", 3},
		{"", 0},
		{"x", 1},
		{"go go go", 1},
	}
	for _, c := range cases {
		if got := UniqueWords(c.s); got != c.want {
			t.Errorf("UniqueWords(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestTopWords(t *testing.T) {
	s := "b b a c c c d"
	cases := []struct {
		n    int
		want []string
	}{
		{2, []string{"c", "b"}},
		{1, []string{"c"}},
		{10, []string{"c", "b", "a", "d"}}, // все: c(3), b(2), потом по алфавиту a, d
		{0, []string{"c", "b", "a", "d"}},
	}
	for _, c := range cases {
		if got := TopWords(s, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("TopWords(%d) = %v, want %v", c.n, got, c.want)
		}
	}
	if got := TopWords("", 3); len(got) != 0 {
		t.Errorf("TopWords(пустая) = %v", got)
	}
}
