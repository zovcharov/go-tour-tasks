package task3

import (
	"reflect"
	"testing"
)

func TestFibUpTo(t *testing.T) {
	cases := []struct {
		limit int
		want  []int
	}{
		{10, []int{0, 1, 1, 2, 3, 5, 8}},
		{1, []int{0, 1, 1}},
		{0, []int{0}},
		{-1, []int{}},
		{100, []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89}},
	}
	for _, c := range cases {
		if got := FibUpTo(c.limit); !reflect.DeepEqual(got, c.want) {
			t.Errorf("FibUpTo(%d) = %v, want %v", c.limit, got, c.want)
		}
	}
}

func TestIsFibonacci(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{0, true},
		{1, true},
		{2, true},
		{3, true},
		{5, true},
		{8, true},
		{13, true},
		{4, false},
		{6, false},
		{7, false},
		{100, false},
		{-5, false},
	}
	for _, c := range cases {
		if got := IsFibonacci(c.n); got != c.want {
			t.Errorf("IsFibonacci(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
