package task2

import "testing"

func TestRename(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	if !Rename(m, "a", "c") {
		t.Error("Rename(a, c) = false")
	}
	if _, ok := m["a"]; ok {
		t.Error("старый ключ остался")
	}
	if m["c"] != 1 {
		t.Errorf("m[c] = %d, want 1", m["c"])
	}
	if m["b"] != 2 {
		t.Error("чужой ключ изменился")
	}

	if Rename(m, "nope", "x") {
		t.Error("Rename(нет ключа) = true")
	}
	if len(m) != 2 {
		t.Errorf("map изменилась: %v", m)
	}

	// oldKey == newKey
	if !Rename(m, "b", "b") {
		t.Error("Rename(b, b) = false")
	}
	if m["b"] != 2 {
		t.Errorf("Rename(b, b) потерял значение: %d", m["b"])
	}
}

func TestRenameAll(t *testing.T) {
	m := map[string]int{"old_a": 1, "old_b": 2, "other": 3}
	n := RenameAll(m, "old_", "new_")
	if n != 2 {
		t.Errorf("переименовано %d, want 2", n)
	}
	if m["new_a"] != 1 || m["new_b"] != 2 {
		t.Errorf("m = %v", m)
	}
	if _, ok := m["old_a"]; ok {
		t.Error("старые ключи остались")
	}
	if m["other"] != 3 {
		t.Error("чужой ключ изменился")
	}

	// пустой префикс — ни один ключ не меняется? (strings.HasPrefix(k, "") == true!)
	// по условию: пустой prefix считаем «не заданным» — 0 переименований
	m2 := map[string]int{"a": 1}
	if got := RenameAll(m2, "", "x"); got != 0 {
		t.Errorf("RenameAll с пустым префиксом = %d, want 0", got)
	}
}
