package task4

import (
	"reflect"
	"testing"
)

func TestStackOps(t *testing.T) {
	s := NewStack()
	if s.Len() != 0 {
		t.Error("новый стек не пуст")
	}
	s.Push(1)
	s.Push(2)
	s.Push(3)
	if s.Len() != 3 {
		t.Errorf("Len = %d", s.Len())
	}
	v, ok := s.Pop()
	if !ok || v != 3 {
		t.Errorf("Pop = (%d, %v)", v, ok)
	}
	v, ok = s.Pop()
	if !ok || v != 2 {
		t.Errorf("Pop = (%d, %v)", v, ok)
	}
	if s.Len() != 1 {
		t.Errorf("Len = %d", s.Len())
	}
	if _, ok := s.Pop(); !ok {
		t.Error("Pop последнего = false")
	}
	if _, ok := s.Pop(); ok {
		t.Error("Pop пустого = true")
	}
}

func TestStackFrom(t *testing.T) {
	s := StackFrom(1, 2, 3)
	if !reflect.DeepEqual(s.ToSlice(), []int{1, 2, 3}) {
		t.Errorf("ToSlice = %v", s.ToSlice())
	}
	v, _ := s.Pop()
	if v != 3 {
		t.Errorf("верхушка = %d, want 3", v)
	}
	empty := StackFrom()
	if empty.Len() != 0 {
		t.Error("StackFrom() не пуст")
	}
}
