package task1

import (
	"reflect"
	"testing"
)

func TestAppend(t *testing.T) {
	cases := []struct {
		nums []int
		x    int
		want []int
	}{
		{[]int{1, 2}, 3, []int{1, 2, 3}},
		{nil, 1, []int{1}},
		{[]int{}, 5, []int{5}},
	}
	for _, c := range cases {
		if got := Append(c.nums, c.x); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Append(%v, %d) = %v, want %v", c.nums, c.x, got, c.want)
		}
	}
}

func TestAppendFront(t *testing.T) {
	cases := []struct {
		nums []int
		x    int
		want []int
	}{
		{[]int{2, 3}, 1, []int{1, 2, 3}},
		{nil, 1, []int{1}},
		{[]int{}, 5, []int{5}},
	}
	for _, c := range cases {
		if got := AppendFront(c.nums, c.x); !reflect.DeepEqual(got, c.want) {
			t.Errorf("AppendFront(%v, %d) = %v, want %v", c.nums, c.x, got, c.want)
		}
	}
}

func TestAppendFrontDoesNotMutate(t *testing.T) {
	nums := make([]int, 2, 10) // запас ёмкости — append мог бы мутировать
	nums[0], nums[1] = 2, 3
	_ = AppendFront(nums, 1)
	if !reflect.DeepEqual(nums, []int{2, 3}) {
		t.Errorf("исходный слайс изменился: %v", nums)
	}
}
