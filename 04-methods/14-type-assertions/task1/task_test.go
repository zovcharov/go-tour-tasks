package task1

import "testing"

func TestAsInt(t *testing.T) {
	cases := []struct {
		v    any
		want int
		ok   bool
	}{
		{42, 42, true},
		{-5, -5, true},
		{"42", 0, false},
		{3.14, 0, false},
		{nil, 0, false},
		{true, 0, false},
	}
	for _, c := range cases {
		got, ok := AsInt(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("AsInt(%v) = (%d, %v), want (%d, %v)", c.v, got, ok, c.want, c.ok)
		}
	}
}

func TestAsString(t *testing.T) {
	cases := []struct {
		v    any
		want string
		ok   bool
	}{
		{"hello", "hello", true},
		{"", "", true},
		{42, "", false},
		{nil, "", false},
	}
	for _, c := range cases {
		got, ok := AsString(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("AsString(%v) = (%q, %v)", c.v, got, ok)
		}
	}
}

func TestAsFloat(t *testing.T) {
	cases := []struct {
		v    any
		want float64
		ok   bool
	}{
		{3.14, 3.14, true},
		{42, 42.0, true},
		{int64(7), 7.0, true},
		{"3.14", 0, false},
		{nil, 0, false},
	}
	for _, c := range cases {
		got, ok := AsFloat(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("AsFloat(%v) = (%v, %v)", c.v, got, ok)
		}
	}
}

func TestMustInt(t *testing.T) {
	if got := MustInt(42); got != 42 {
		t.Errorf("MustInt(42) = %d", got)
	}
	// паника на неверном типе
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustInt(\"x\") не запаниковал")
		}
	}()
	MustInt("x")
}
