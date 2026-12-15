package task4

import (
	"reflect"
	"testing"
)

func TestInsert(t *testing.T) {
	cases := []struct {
		s    []int
		i    int
		x    int
		want []int
	}{
		{[]int{1, 3}, 1, 2, []int{1, 2, 3}},
		{[]int{2, 3}, 0, 1, []int{1, 2, 3}},
		{[]int{1, 2}, 2, 3, []int{1, 2, 3}},
		{[]int{1, 2}, 100, 3, []int{1, 2, 3}},
		{[]int{1, 2}, -5, 0, []int{0, 1, 2}},
		{nil, 0, 1, []int{1}},
		{[]int{}, 0, 1, []int{1}},
	}
	for _, c := range cases {
		if got := Insert(c.s, c.i, c.x); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Insert(%v, %d, %d) = %v, want %v", c.s, c.i, c.x, got, c.want)
		}
	}
}

func TestRemove(t *testing.T) {
	cases := []struct {
		s    []int
		i    int
		want []int
	}{
		{[]int{1, 2, 3}, 0, []int{2, 3}},
		{[]int{1, 2, 3}, 1, []int{1, 3}},
		{[]int{1, 2, 3}, 2, []int{1, 2}},
		{[]int{1, 2, 3}, 5, []int{1, 2, 3}},
		{[]int{1, 2, 3}, -1, []int{1, 2, 3}},
		{[]int{1}, 0, []int{}},
		{nil, 0, []int{}},
	}
	for _, c := range cases {
		if got := Remove(c.s, c.i); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Remove(%v, %d) = %v, want %v", c.s, c.i, got, c.want)
		}
	}
}

func TestDoesNotMutateInput(t *testing.T) {
	s := make([]int, 3, 10)
	copy(s, []int{1, 2, 3})
	_ = Insert(s, 1, 99)
	_ = Remove(s, 1)
	if !reflect.DeepEqual(s, []int{1, 2, 3}) {
		t.Errorf("вход изменился: %v", s)
	}
}
