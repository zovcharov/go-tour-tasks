package task3

import (
	"reflect"
	"testing"
)

func TestTrim(t *testing.T) {
	cases := []struct {
		s           []int
		left, right int
		want        []int
	}{
		{[]int{1, 2, 3, 4, 5}, 1, 1, []int{2, 3, 4}},
		{[]int{1, 2, 3}, 0, 0, []int{1, 2, 3}},
		{[]int{1, 2, 3}, 1, 0, []int{2, 3}},
		{[]int{1, 2, 3}, 0, 1, []int{1, 2}},
		{[]int{1, 2, 3}, -5, -5, []int{1, 2, 3}},
	}
	for _, c := range cases {
		got := Trim(c.s, c.left, c.right)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Trim(%v, %d, %d) = %v, want %v", c.s, c.left, c.right, got, c.want)
		}
	}
}

func TestTrimEmptyResult(t *testing.T) {
	cases := []struct {
		s           []int
		left, right int
	}{
		{[]int{1, 2, 3}, 2, 2},
		{[]int{1, 2, 3}, 3, 0},
		{[]int{1, 2, 3}, 10, 10},
		{[]int{}, 0, 0},
		{[]int{}, 1, 1},
		{nil, 0, 0},
		{nil, 5, 5},
	}
	for _, c := range cases {
		// пустой результат: и nil, и []int{} допустимы, главное — без паники
		if got := Trim(c.s, c.left, c.right); len(got) != 0 {
			t.Errorf("Trim(%v, %d, %d) = %v, want пустой", c.s, c.left, c.right, got)
		}
	}
}
