package task2

import "testing"

func TestToFloat64(t *testing.T) {
	cases := []struct {
		v    any
		want float64
		ok   bool
	}{
		{42, 42, true},
		{int64(7), 7, true},
		{float32(1.5), 1.5, true},
		{3.14, 3.14, true},
		{"2.5", 2.5, true},
		{"-3", -3, true},
		{"abc", 0, false},
		{true, 1, true},
		{false, 0, true},
		{nil, 0, false},
		{[]int{1}, 0, false},
	}
	for _, c := range cases {
		got, ok := ToFloat64(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("ToFloat64(%v) = (%v, %v), want (%v, %v)", c.v, got, ok, c.want, c.ok)
		}
	}
}

func TestSumAll(t *testing.T) {
	cases := []struct {
		values []any
		want   float64
	}{
		{[]any{1, 2.5, "3", true}, 7.5},
		{[]any{1, "abc", nil}, 1},
		{nil, 0},
		{[]any{}, 0},
		{[]any{int64(10), float32(0.5)}, 10.5},
	}
	for _, c := range cases {
		if got := SumAll(c.values...); got != c.want {
			t.Errorf("SumAll(%v) = %v, want %v", c.values, got, c.want)
		}
	}
}
