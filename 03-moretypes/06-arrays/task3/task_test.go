package task3

import "testing"

var arr = [10]int{5, 3, 8, 3, 1, 9, 3, 7, 0, 2}

func TestContains(t *testing.T) {
	cases := []struct {
		x    int
		want bool
	}{
		{5, true},
		{3, true},
		{0, true},
		{4, false},
		{10, false},
		{-1, false},
	}
	for _, c := range cases {
		if got := Contains(arr, c.x); got != c.want {
			t.Errorf("Contains(%d) = %v, want %v", c.x, got, c.want)
		}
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
		{2, 9},
		{4, -1},
		{-7, -1},
	}
	for _, c := range cases {
		if got := IndexOf(arr, c.x); got != c.want {
			t.Errorf("IndexOf(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		x    int
		want int
	}{
		{3, 3},
		{5, 1},
		{4, 0},
		{0, 1},
	}
	for _, c := range cases {
		if got := Count(arr, c.x); got != c.want {
			t.Errorf("Count(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}
