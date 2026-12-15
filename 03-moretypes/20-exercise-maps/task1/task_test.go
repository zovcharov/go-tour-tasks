package task1

import "testing"

func TestWordCount(t *testing.T) {
	cases := []struct {
		s    string
		want map[string]int
	}{
		{"go go gophers", map[string]int{"go": 2, "gophers": 1}},
		{"one", map[string]int{"one": 1}},
		{"", map[string]int{}},
		{"   ", map[string]int{}},
		{"a a a", map[string]int{"a": 3}},
		{"Go go", map[string]int{"Go": 1, "go": 1}},
		{"  many   spaces  ", map[string]int{"many": 1, "spaces": 1}},
	}
	for _, c := range cases {
		got := WordCount(c.s)
		if got == nil {
			t.Errorf("WordCount(%q) = nil", c.s)
			continue
		}
		if len(got) != len(c.want) {
			t.Errorf("WordCount(%q) = %v, want %v", c.s, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("WordCount(%q)[%q] = %d, want %d", c.s, k, got[k], v)
			}
		}
	}
}
