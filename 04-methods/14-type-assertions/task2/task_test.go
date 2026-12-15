package task2

import (
	"reflect"
	"testing"
)

func TestToInt(t *testing.T) {
	cases := []struct {
		v    any
		want int
		ok   bool
	}{
		{42, 42, true},
		{int64(7), 7, true},
		{3.9, 3, true}, // дробная часть отбрасывается
		{"123", 123, true},
		{"abc", 0, false},
		{true, 0, false},
		{nil, 0, false},
	}
	for _, c := range cases {
		got, ok := ToInt(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("ToInt(%v) = (%d, %v), want (%d, %v)", c.v, got, ok, c.want, c.ok)
		}
	}
}

func TestToString(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{"hello", "hello"},
		{42, "42"},
		{3.5, "3.5"},
		{true, "true"},
		{[]int{1}, ""},
		{nil, ""},
	}
	for _, c := range cases {
		if got := ToString(c.v); got != c.want {
			t.Errorf("ToString(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestToBool(t *testing.T) {
	cases := []struct {
		v    any
		want bool
		ok   bool
	}{
		{true, true, true},
		{false, false, true},
		{"true", true, true},
		{"false", false, true},
		{"1", true, true},
		{"yes", false, false},
		{42, false, false},
	}
	for _, c := range cases {
		got, ok := ToBool(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("ToBool(%v) = (%v, %v), want (%v, %v)", c.v, got, ok, c.want, c.ok)
		}
	}
}

func TestToStringSlice(t *testing.T) {
	got, ok := ToStringSlice([]string{"a", "b"})
	if !ok || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("ToStringSlice([]string) = %v, %v", got, ok)
	}
	got, ok = ToStringSlice([]any{"a", "b"})
	if !ok || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("ToStringSlice([]any) = %v, %v", got, ok)
	}
	if _, ok := ToStringSlice([]any{"a", 1}); ok {
		t.Error("ToStringSlice(со смешанными) = true")
	}
	if _, ok := ToStringSlice("not a slice"); ok {
		t.Error("ToStringSlice(строка) = true")
	}
}
