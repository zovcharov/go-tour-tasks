package task2

import (
	"reflect"
	"testing"
)

func TestConcat(t *testing.T) {
	cases := []struct{ a, b, want []int }{
		{[]int{1, 2}, []int{3, 4}, []int{1, 2, 3, 4}},
		{nil, []int{1}, []int{1}},
		{[]int{1}, nil, []int{1}},
		{nil, nil, []int{}},
	}
	for _, c := range cases {
		if got := Concat(c.a, c.b); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Concat(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestConcatDoesNotMutate(t *testing.T) {
	a := make([]int, 2, 10)
	a[0], a[1] = 1, 2
	b := []int{3}
	_ = Concat(a, b)
	if !reflect.DeepEqual(a, []int{1, 2}) || len(a) != 2 {
		t.Errorf("a изменился: %v", a)
	}
}

func TestConcatAll(t *testing.T) {
	cases := []struct {
		slices [][]int
		want   []int
	}{
		{[][]int{{1}, {2}, {3}}, []int{1, 2, 3}},
		{[][]int{{1, 2}, {}, {3}}, []int{1, 2, 3}},
		{[][]int{}, []int{}},
		{[][]int{nil, nil}, []int{}},
	}
	for _, c := range cases {
		if got := ConcatAll(c.slices...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ConcatAll = %v, want %v", got, c.want)
		}
	}
}

func TestInterleave(t *testing.T) {
	cases := []struct{ a, b, want []int }{
		{[]int{1, 3}, []int{2, 4}, []int{1, 2, 3, 4}},
		{[]int{1}, []int{2, 4, 6}, []int{1, 2, 4, 6}},
		{[]int{1, 3, 5}, []int{2}, []int{1, 2, 3, 5}},
		{nil, []int{1}, []int{1}},
		{nil, nil, []int{}},
	}
	for _, c := range cases {
		if got := Interleave(c.a, c.b); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Interleave(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
