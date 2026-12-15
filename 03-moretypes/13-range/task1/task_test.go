package task1

import "testing"

func TestSum(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3}, 6},
		{nil, 0},
		{[]int{}, 0},
		{[]int{-1, 1}, 0},
		{[]int{100}, 100},
	}
	for _, c := range cases {
		if got := Sum(c.nums); got != c.want {
			t.Errorf("Sum(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

func TestSumEven(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3, 4}, 6},
		{[]int{1, 3, 5}, 0},
		{nil, 0},
		{[]int{0, 2, -4}, -2},
	}
	for _, c := range cases {
		if got := SumEven(c.nums); got != c.want {
			t.Errorf("SumEven(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

func TestProduct(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3, 4}, 24},
		{nil, 1},
		{[]int{}, 1},
		{[]int{5}, 5},
		{[]int{2, 0, 3}, 0},
		{[]int{-1, -1}, 1},
	}
	for _, c := range cases {
		if got := Product(c.nums); got != c.want {
			t.Errorf("Product(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}
