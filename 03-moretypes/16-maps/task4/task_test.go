package task4

import (
	"sort"
	"testing"
)

func TestInvert(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Invert(m)
	want := map[int]string{1: "a", 2: "b", 3: "c"}
	if len(got) != len(want) {
		t.Fatalf("Invert = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("got[%d] = %q, want %q", k, got[k], v)
		}
	}
}

func TestInvertEmpty(t *testing.T) {
	got := Invert(nil)
	if got == nil {
		t.Error("Invert(nil) = nil, want пустую map")
	}
	if len(got) != 0 {
		t.Errorf("Invert(nil) = %v", got)
	}
}

func TestKeysOfValuesOf(t *testing.T) {
	m := map[string]int{"x": 10, "y": 20}
	keys := KeysOf(m)
	sort.Strings(keys)
	if len(keys) != 2 || keys[0] != "x" || keys[1] != "y" {
		t.Errorf("KeysOf = %v", keys)
	}
	vals := ValuesOf(m)
	sort.Ints(vals)
	if len(vals) != 2 || vals[0] != 10 || vals[1] != 20 {
		t.Errorf("ValuesOf = %v", vals)
	}
	if got := KeysOf(nil); len(got) != 0 {
		t.Errorf("KeysOf(nil) = %v", got)
	}
}
