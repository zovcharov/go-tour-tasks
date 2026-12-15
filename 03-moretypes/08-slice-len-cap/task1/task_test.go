package task1

import "testing"

func TestLenCap(t *testing.T) {
	cases := []struct {
		s        []int
		len, cap int
	}{
		{make([]int, 3, 10), 3, 10},
		{make([]int, 5), 5, 5},
		{[]int{1, 2, 3}, 3, 3},
		{nil, 0, 0},
		{make([]int, 0, 7), 0, 7},
	}
	for _, c := range cases {
		l, cp := LenCap(c.s)
		if l != c.len || cp != c.cap {
			t.Errorf("LenCap = (%d, %d), want (%d, %d)", l, cp, c.len, c.cap)
		}
	}
}

func TestHasRoom(t *testing.T) {
	cases := []struct {
		s    []int
		want bool
	}{
		{make([]int, 3, 10), true},
		{make([]int, 5, 5), false},
		{[]int{1}, false},
		{make([]int, 0, 1), true},
		{nil, false},
	}
	for _, c := range cases {
		if got := HasRoom(c.s); got != c.want {
			t.Errorf("HasRoom(len=%d, cap=%d) = %v, want %v", len(c.s), cap(c.s), got, c.want)
		}
	}
}

func TestRoom(t *testing.T) {
	cases := []struct {
		s    []int
		want int
	}{
		{make([]int, 3, 10), 7},
		{make([]int, 5, 5), 0},
		{make([]int, 0, 4), 4},
		{nil, 0},
	}
	for _, c := range cases {
		if got := Room(c.s); got != c.want {
			t.Errorf("Room = %d, want %d", got, c.want)
		}
	}
}
