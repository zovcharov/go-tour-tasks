package task5

import (
	"reflect"
	"testing"
)

func TestFirstN(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	cases := []struct {
		n    int
		want []int
	}{
		{2, []int{1, 2}},
		{0, []int{}},
		{-1, []int{}},
		{5, []int{1, 2, 3, 4, 5}},
		{100, []int{1, 2, 3, 4, 5}},
	}
	for _, c := range cases {
		if got := FirstN(nums, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("FirstN(%d) = %v, want %v", c.n, got, c.want)
		}
	}
	if got := FirstN(nil, 3); len(got) != 0 {
		t.Errorf("FirstN(nil, 3) = %v", got)
	}
}

func TestLastN(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	cases := []struct {
		n    int
		want []int
	}{
		{2, []int{4, 5}},
		{0, []int{}},
		{-1, []int{}},
		{5, []int{1, 2, 3, 4, 5}},
		{100, []int{1, 2, 3, 4, 5}},
	}
	for _, c := range cases {
		if got := LastN(nums, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("LastN(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestMiddle(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5}, []int{2, 3, 4}},
		{[]int{1, 2}, []int{}},
		{[]int{1}, []int{}},
		{[]int{}, []int{}},
		{nil, []int{}},
	}
	for _, c := range cases {
		if got := Middle(c.nums); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Middle(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}
