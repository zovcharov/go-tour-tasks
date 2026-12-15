package task2

import "testing"

func TestBox(t *testing.T) {
	b := NewBox(42)
	if b.Get() != 42 {
		t.Errorf("Get = %v", b.Get())
	}
	if b.IsEmpty() {
		t.Error("IsEmpty = true")
	}
	if b.Type() != "int" {
		t.Errorf("Type = %q", b.Type())
	}
	if b.String() != "Box(42)" {
		t.Errorf("String = %q", b.String())
	}

	b.Set("hello")
	if b.Get() != "hello" || b.Type() != "string" {
		t.Errorf("после Set: %v %q", b.Get(), b.Type())
	}
	if b.String() != "Box(hello)" {
		t.Errorf("String = %q", b.String())
	}

	b.Set(nil)
	if !b.IsEmpty() || b.Type() != "<nil>" || b.String() != "Box(empty)" {
		t.Errorf("после Set(nil): %v %q %q", b.IsEmpty(), b.Type(), b.String())
	}
}

func TestNilBox(t *testing.T) {
	var b *Box
	if b.Get() != nil {
		t.Error("nil.Get() != nil")
	}
	if !b.IsEmpty() {
		t.Error("nil.IsEmpty() = false")
	}
	b.Set(1) // no-op, без паники
}
