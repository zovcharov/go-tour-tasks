package task3

import "testing"

func TestRemove(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	if !Remove(m, "a") {
		t.Error("Remove(a) = false")
	}
	if Remove(m, "a") {
		t.Error("повторный Remove(a) = true")
	}
	if _, exists := m["a"]; exists {
		t.Error("ключ a остался")
	}
	if Remove(nil, "x") {
		t.Error("Remove(nil) = true")
	}
}

func TestSize(t *testing.T) {
	cases := []struct {
		m    map[string]int
		want int
	}{
		{map[string]int{"a": 1, "b": 2}, 2},
		{map[string]int{}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := Size(c.m); got != c.want {
			t.Errorf("Size = %d, want %d", got, c.want)
		}
	}
}

func TestClear(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	Clear(m)
	if len(m) != 0 {
		t.Errorf("после Clear len = %d", len(m))
	}
	if m == nil {
		t.Error("Clear не должен обнулять саму map")
	}
	Clear(nil)
	Clear(map[string]int{})
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		m    map[string]int
		want bool
	}{
		{map[string]int{}, true},
		{nil, true},
		{map[string]int{"a": 1}, false},
	}
	for _, c := range cases {
		if got := IsEmpty(c.m); got != c.want {
			t.Errorf("IsEmpty = %v, want %v", got, c.want)
		}
	}
}
