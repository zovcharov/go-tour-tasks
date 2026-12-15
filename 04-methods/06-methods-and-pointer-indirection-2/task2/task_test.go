package task2

import "testing"

func TestIncrementValueMap(t *testing.T) {
	m := map[string]Score{"ann": {Points: 10}}
	if !IncrementWrong(m, "ann") {
		t.Error("IncrementWrong = false")
	}
	if m["ann"].Points != 11 {
		t.Errorf("после инкремента: %d", m["ann"].Points)
	}
	if IncrementWrong(m, "nobody") {
		t.Error("IncrementWrong(нет ключа) = true")
	}
}

func TestIncrementPointerMap(t *testing.T) {
	s := &Score{Points: 5}
	m := map[string]*Score{"bob": s}
	if !IncrementByPointer(m, "bob") {
		t.Error("IncrementByPointer = false")
	}
	if m["bob"].Points != 6 {
		t.Errorf("после инкремента: %d", m["bob"].Points)
	}
	// исходный указатель видит то же значение
	if s.Points != 6 {
		t.Errorf("объект по указателю: %d", s.Points)
	}
	if IncrementByPointer(m, "ghost") {
		t.Error("IncrementByPointer(нет ключа) = true")
	}
	if IncrementByPointer(nil, "x") {
		t.Error("nil map")
	}
}
