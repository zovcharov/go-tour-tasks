package task1

import "testing"

func TestTypeName(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "int"},
		{"hello", "string"},
		{true, "bool"},
		{3.14, "float64"},
		{nil, "nil"},
		{[]int{1}, "unknown"},
		{int64(5), "unknown"},
	}
	for _, c := range cases {
		if got := TypeName(c.v); got != c.want {
			t.Errorf("TypeName(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestStringify(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "number: 42"},
		{"hello", "text: hello"},
		{true, "flag: true"},
		{false, "flag: false"},
		{3.14, "number: 3.14"},
		{[]int{1}, "other"},
		{nil, "other"},
	}
	for _, c := range cases {
		if got := Stringify(c.v); got != c.want {
			t.Errorf("Stringify(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}
