package task2

import "testing"

func TestNewCounter(t *testing.T) {
	m := NewCounter()
	if m == nil {
		t.Fatal("NewCounter вернула nil — запись будет паниковать")
	}
	if len(m) != 0 {
		t.Errorf("len = %d, want 0", len(m))
	}
	m["x"] = 1 // должно работать без паники
	if m["x"] != 1 {
		t.Error("запись не работает")
	}
}

func TestNewRegistry(t *testing.T) {
	m := NewRegistry()
	if m == nil {
		t.Fatal("NewRegistry вернула nil")
	}
	m["key"] = "value"
	if m["key"] != "value" {
		t.Error("запись не работает")
	}
}

func TestIsNilMap(t *testing.T) {
	if !IsNilMap(nil) {
		t.Error("IsNilMap(nil) = false")
	}
	if IsNilMap(NewCounter()) {
		t.Error("IsNilMap(пустой литерал) = true")
	}
	var zero map[string]int
	if !IsNilMap(zero) {
		t.Error("IsNilMap(нулевое значение) = false")
	}
}
