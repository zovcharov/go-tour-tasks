package task5

import (
	"reflect"
	"testing"
)

func TestEqual(t *testing.T) {
	cases := []struct {
		a, b any
		want bool
	}{
		{1, 1, true},
		{1, 2, false},
		{"a", "a", true},
		{1, "1", false}, // разные типы
		{nil, nil, true},
		{nil, 1, false},
		{1.5, 1.5, true},
		{true, true, true},
	}
	for _, c := range cases {
		if got := Equal(c.a, c.b); got != c.want {
			t.Errorf("Equal(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestContainsIndexOf(t *testing.T) {
	values := []any{1, "a", 2.5, true}
	if !Contains(values, "a") {
		t.Error("Contains(a) = false")
	}
	if Contains(values, 2) {
		t.Error("Contains(2 int) = true — в слайсе 2.5 float")
	}
	if got := IndexOf(values, 2.5); got != 2 {
		t.Errorf("IndexOf(2.5) = %d", got)
	}
	if got := IndexOf(values, "x"); got != -1 {
		t.Errorf("IndexOf(x) = %d", got)
	}
	if Contains(nil, 1) {
		t.Error("Contains(nil) = true")
	}
}

func TestUnique(t *testing.T) {
	values := []any{1, "a", 1, "b", "a", 2}
	got := Unique(values)
	want := []any{1, "a", "b", 2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Unique = %v, want %v", got, want)
	}
	if got := Unique(nil); len(got) != 0 {
		t.Errorf("Unique(nil) = %v", got)
	}
}
