package task5

import (
	"reflect"
	"testing"
)

func TestUnique(t *testing.T) {
	cases := []struct {
		s    []int
		want []int
	}{
		{[]int{1, 2, 2, 3, 1}, []int{1, 2, 3}},
		{[]int{5, 5, 5}, []int{5}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{nil, []int{}},
		{[]int{}, []int{}},
		{[]int{3, 1, 3, 2, 1}, []int{3, 1, 2}},
	}
	for _, c := range cases {
		if got := Unique(c.s); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Unique(%v) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestFilterEven(t *testing.T) {
	cases := []struct {
		s    []int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{[]int{1, 3, 5}, []int{}},
		{[]int{0, -2, 4}, []int{0, -2, 4}},
		{nil, []int{}},
	}
	for _, c := range cases {
		if got := FilterEven(c.s); !reflect.DeepEqual(got, c.want) {
			t.Errorf("FilterEven(%v) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestFilterPositive(t *testing.T) {
	cases := []struct {
		s    []int
		want []int
	}{
		{[]int{-1, 0, 1, 2, -3}, []int{1, 2}},
		{[]int{-1, -2}, []int{}},
		{[]int{5}, []int{5}},
		{nil, []int{}},
	}
	for _, c := range cases {
		if got := FilterPositive(c.s); !reflect.DeepEqual(got, c.want) {
			t.Errorf("FilterPositive(%v) = %v, want %v", c.s, got, c.want)
		}
	}
}
