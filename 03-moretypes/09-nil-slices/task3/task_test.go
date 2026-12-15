package task3

import "testing"

func TestSafeFirst(t *testing.T) {
	cases := []struct {
		s    []int
		want int
		ok   bool
	}{
		{nil, 0, false},
		{[]int{}, 0, false},
		{[]int{9}, 9, true},
		{[]int{1, 2}, 1, true},
	}
	for _, c := range cases {
		got, ok := SafeFirst(c.s)
		if got != c.want || ok != c.ok {
			t.Errorf("SafeFirst(%v) = (%d, %v), want (%d, %v)", c.s, got, ok, c.want, c.ok)
		}
	}
}

func TestSum(t *testing.T) {
	cases := []struct {
		s    []int
		want int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1, 2, 3}, 6},
		{[]int{-5}, -5},
	}
	for _, c := range cases {
		if got := Sum(c.s); got != c.want {
			t.Errorf("Sum(%v) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		s    []int
		x    int
		want int
	}{
		{nil, 1, 0},
		{[]int{}, 1, 0},
		{[]int{1, 1, 2}, 1, 2},
		{[]int{5}, 4, 0},
	}
	for _, c := range cases {
		if got := Count(c.s, c.x); got != c.want {
			t.Errorf("Count(%v, %d) = %d, want %d", c.s, c.x, got, c.want)
		}
	}
}
