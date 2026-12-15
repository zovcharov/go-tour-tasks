package task4

import (
	"sort"
	"testing"
)

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Keys(m)
	sort.Strings(got)
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Errorf("Keys = %v", got)
	}
	if got := Keys(nil); len(got) != 0 {
		t.Errorf("Keys(nil) = %v", got)
	}
	if got := Keys(map[string]int{}); len(got) != 0 {
		t.Errorf("Keys(пустая) = %v", got)
	}
}

func TestValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Values(m)
	sort.Ints(got)
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("Values = %v", got)
	}
}

func TestSumValues(t *testing.T) {
	cases := []struct {
		m    map[string]int
		want int
	}{
		{map[string]int{"a": 1, "b": 2}, 3},
		{nil, 0},
		{map[string]int{}, 0},
		{map[string]int{"x": -5}, -5},
	}
	for _, c := range cases {
		if got := SumValues(c.m); got != c.want {
			t.Errorf("SumValues = %d, want %d", got, c.want)
		}
	}
}

func TestHasValue(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	if !HasValue(m, 2) {
		t.Error("HasValue(2) = false")
	}
	if HasValue(m, 3) {
		t.Error("HasValue(3) = true")
	}
	if HasValue(nil, 1) {
		t.Error("HasValue(nil, 1) = true")
	}
}
