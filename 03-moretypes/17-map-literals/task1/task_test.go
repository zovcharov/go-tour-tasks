package task1

import "testing"

func TestWeekdays(t *testing.T) {
	w := Weekdays()
	if len(w) != 7 {
		t.Errorf("len(Weekdays()) = %d, want 7", len(w))
	}
	want := map[string]int{
		"mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6, "sun": 7,
	}
	for k, v := range want {
		if w[k] != v {
			t.Errorf("Weekdays[%q] = %d, want %d", k, w[k], v)
		}
	}
}

func TestVowelSet(t *testing.T) {
	v := VowelSet()
	if len(v) != 5 {
		t.Errorf("len(VowelSet()) = %d, want 5", len(v))
	}
	for _, r := range "aeiou" {
		if !v[r] {
			t.Errorf("VowelSet не содержит %q", r)
		}
	}
}

func TestIsVowel(t *testing.T) {
	cases := []struct {
		r    rune
		want bool
	}{
		{'a', true},
		{'e', true},
		{'u', true},
		{'b', false},
		{'z', false},
		{'A', false}, // только строчные
		{'1', false},
	}
	for _, c := range cases {
		if got := IsVowel(c.r); got != c.want {
			t.Errorf("IsVowel(%q) = %v, want %v", c.r, got, c.want)
		}
	}
}
