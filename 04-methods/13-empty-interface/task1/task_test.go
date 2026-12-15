package task1

import "testing"

func TestTypeOf(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "int"},
		{"hello", "string"},
		{3.14, "float64"},
		{true, "bool"},
		{[]int{1}, "[]int"},
		{nil, "<nil>"},
	}
	for _, c := range cases {
		if got := TypeOf(c.v); got != c.want {
			t.Errorf("TypeOf(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestValueOf(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "42"},
		{"hello", "hello"},
		{3.5, "3.5"},
		{true, "true"},
	}
	for _, c := range cases {
		if got := ValueOf(c.v); got != c.want {
			t.Errorf("ValueOf(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestDescribe(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "int: 42"},
		{"hi", "string: hi"},
		{nil, "<nil>"},
		{true, "bool: true"},
	}
	for _, c := range cases {
		if got := Describe(c.v); got != c.want {
			t.Errorf("Describe(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}
