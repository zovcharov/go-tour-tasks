package task5

import (
	"reflect"
	"testing"
)

func TestSetBasics(t *testing.T) {
	s := NewStringSet()
	if s == nil {
		t.Fatal("NewStringSet = nil")
	}
	if s.Len() != 0 {
		t.Errorf("Len = %d", s.Len())
	}
	s.Add("a")
	s.Add("b")
	s.Add("a") // дубликат
	if s.Len() != 2 {
		t.Errorf("Len после дубликата = %d", s.Len())
	}
	if !s.Has("a") || !s.Has("b") {
		t.Error("Has не находит элементы")
	}
	if s.Has("c") {
		t.Error("Has(c) = true")
	}
	s.Remove("a")
	if s.Has("a") {
		t.Error("после Remove(a) Has(a) = true")
	}
	if s.Len() != 1 {
		t.Errorf("Len = %d", s.Len())
	}
	s.Remove("нет") // no-op
}

func TestToSlice(t *testing.T) {
	s := NewStringSet()
	s.Add("c")
	s.Add("a")
	s.Add("b")
	got := s.ToSlice()
	if !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("ToSlice = %v", got)
	}
	if got := NewStringSet().ToSlice(); len(got) != 0 {
		t.Errorf("ToSlice пустого = %v", got)
	}
}

func TestUnion(t *testing.T) {
	a := NewStringSet()
	a.Add("x")
	a.Add("y")
	b := NewStringSet()
	b.Add("y")
	b.Add("z")
	u := a.Union(b)
	if u.Len() != 3 || !u.Has("x") || !u.Has("y") || !u.Has("z") {
		t.Errorf("Union = %v", u.ToSlice())
	}
	// исходные не изменились
	if a.Len() != 2 || b.Len() != 2 {
		t.Error("Union изменил исходные множества")
	}
}
