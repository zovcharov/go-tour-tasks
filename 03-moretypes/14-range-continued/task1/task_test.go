package task1

import "testing"

func TestSum(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3}, 6},
		{nil, 0},
		{[]int{-1, 1}, 0},
	}
	for _, c := range cases {
		if got := Sum(c.nums); got != c.want {
			t.Errorf("Sum = %d, want %d", got, c.want)
		}
	}
}

func TestAllPositive(t *testing.T) {
	cases := []struct {
		nums []int
		want bool
	}{
		{[]int{1, 2, 3}, true},
		{[]int{1, -2, 3}, false},
		{[]int{0, 1}, false},
		{nil, true},
		{[]int{}, true},
		{[]int{5}, true},
	}
	for _, c := range cases {
		if got := AllPositive(c.nums); got != c.want {
			t.Errorf("AllPositive(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}

func TestAnyZero(t *testing.T) {
	cases := []struct {
		nums []int
		want bool
	}{
		{[]int{1, 0, 3}, true},
		{[]int{1, 2, 3}, false},
		{nil, false},
		{[]int{0}, true},
	}
	for _, c := range cases {
		if got := AnyZero(c.nums); got != c.want {
			t.Errorf("AnyZero(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}
