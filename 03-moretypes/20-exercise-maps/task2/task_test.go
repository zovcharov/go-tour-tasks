package task2

import "testing"

func TestRuneFreq(t *testing.T) {
	cases := []struct {
		s    string
		want map[rune]int
	}{
		{"aab", map[rune]int{'a': 2, 'b': 1}},
		{"", map[rune]int{}},
		{"ёёж", map[rune]int{'ё': 2, 'ж': 1}},
		{"abc", map[rune]int{'a': 1, 'b': 1, 'c': 1}},
	}
	for _, c := range cases {
		got := RuneFreq(c.s)
		if len(got) != len(c.want) {
			t.Errorf("RuneFreq(%q) = %v, want %v", c.s, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("RuneFreq(%q)[%q] = %d, want %d", c.s, k, got[k], v)
			}
		}
	}
}

func TestMostFrequentRune(t *testing.T) {
	cases := []struct {
		s     string
		r     rune
		count int
	}{
		{"aab", 'a', 2},
		{"", 0, 0},
		{"abc", 'a', 1},  // все по разу — первая
		{"abca", 'a', 2},
		{"xyx", 'x', 2},
	}
	for _, c := range cases {
		r, n := MostFrequentRune(c.s)
		if r != c.r || n != c.count {
			t.Errorf("MostFrequentRune(%q) = (%q, %d), want (%q, %d)",
				c.s, r, n, c.r, c.count)
		}
	}
}
