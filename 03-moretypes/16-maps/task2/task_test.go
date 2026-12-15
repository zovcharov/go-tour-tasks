package task2

import "testing"

func TestSet(t *testing.T) {
	m := map[string]int{}
	Set(m, "a", 1)
	Set(m, "a", 2)
	if m["a"] != 2 {
		t.Errorf("m[a] = %d, want 2", m["a"])
	}
	Set(nil, "x", 1) // не должно паниковать
}

func TestAdd(t *testing.T) {
	m := map[string]int{}
	Add(m, "counter", 1)
	Add(m, "counter", 5)
	if m["counter"] != 6 {
		t.Errorf("m[counter] = %d, want 6", m["counter"])
	}
	Add(m, "new", -3)
	if m["new"] != -3 {
		t.Errorf("m[new] = %d, want -3", m["new"])
	}
	Add(nil, "x", 1)
}

func TestSetDefault(t *testing.T) {
	m := map[string]int{"a": 10}
	SetDefault(m, "a", 99)
	if m["a"] != 10 {
		t.Errorf("существующий ключ перезаписан: %d", m["a"])
	}
	SetDefault(m, "b", 99)
	if m["b"] != 99 {
		t.Errorf("m[b] = %d, want 99", m["b"])
	}
	SetDefault(nil, "x", 1)
}
