package task2

import "testing"

func TestFirst(t *testing.T) {
	cases := []struct {
		nums []int
		want int
		ok   bool
	}{
		{nil, 0, false},
		{[]int{}, 0, false},
		{[]int{7}, 7, true},
		{[]int{1, 2, 3}, 1, true},
		{[]int{-5}, -5, true},
	}
	for _, c := range cases {
		got, ok := First(c.nums)
		if got != c.want || ok != c.ok {
			t.Errorf("First(%v) = (%d, %v), want (%d, %v)", c.nums, got, ok, c.want, c.ok)
		}
	}
}

func TestLast(t *testing.T) {
	cases := []struct {
		nums []int
		want int
		ok   bool
	}{
		{nil, 0, false},
		{[]int{}, 0, false},
		{[]int{7}, 7, true},
		{[]int{1, 2, 3}, 3, true},
	}
	for _, c := range cases {
		got, ok := Last(c.nums)
		if got != c.want || ok != c.ok {
			t.Errorf("Last(%v) = (%d, %v), want (%d, %v)", c.nums, got, ok, c.want, c.ok)
		}
	}
}

func TestAt(t *testing.T) {
	nums := []int{10, 20, 30}
	cases := []struct {
		i    int
		want int
		ok   bool
	}{
		{0, 10, true},
		{2, 30, true},
		{3, 0, false},
		{-1, 0, false},
		{100, 0, false},
	}
	for _, c := range cases {
		got, ok := At(nums, c.i)
		if got != c.want || ok != c.ok {
			t.Errorf("At(nums, %d) = (%d, %v), want (%d, %v)", c.i, got, ok, c.want, c.ok)
		}
	}
	if got, ok := At(nil, 0); got != 0 || ok {
		t.Errorf("At(nil, 0) = (%d, %v)", got, ok)
	}
}
