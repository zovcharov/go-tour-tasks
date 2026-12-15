package task4

import "testing"

var nums = []int{5, 3, 8, 3, 1, 9, 3}

func TestContains(t *testing.T) {
	cases := []struct {
		x    int
		want bool
	}{
		{8, true},
		{3, true},
		{4, false},
		{-1, false},
	}
	for _, c := range cases {
		if got := Contains(nums, c.x); got != c.want {
			t.Errorf("Contains(%d) = %v, want %v", c.x, got, c.want)
		}
	}
	if Contains(nil, 1) {
		t.Error("Contains(nil, 1) = true")
	}
}

func TestIndexOf(t *testing.T) {
	cases := []struct {
		x    int
		want int
	}{
		{5, 0},
		{3, 1},
		{9, 5},
		{4, -1},
	}
	for _, c := range cases {
		if got := IndexOf(nums, c.x); got != c.want {
			t.Errorf("IndexOf(%d) = %d, want %d", c.x, got, c.want)
		}
	}
	if got := IndexOf(nil, 1); got != -1 {
		t.Errorf("IndexOf(nil, 1) = %d", got)
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		x    int
		want int
	}{
		{3, 3},
		{8, 1},
		{4, 0},
	}
	for _, c := range cases {
		if got := Count(nums, c.x); got != c.want {
			t.Errorf("Count(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestFindMax(t *testing.T) {
	cases := []struct {
		nums []int
		want int
		ok   bool
	}{
		{[]int{1, 5, 3}, 5, true},
		{[]int{-1, -5, -3}, -1, true},
		{[]int{7}, 7, true},
		{nil, 0, false},
		{[]int{}, 0, false},
	}
	for _, c := range cases {
		got, ok := FindMax(c.nums)
		if got != c.want || ok != c.ok {
			t.Errorf("FindMax(%v) = (%d, %v), want (%d, %v)", c.nums, got, ok, c.want, c.ok)
		}
	}
}
