package task1

import "testing"

func TestSum5(t *testing.T) {
	cases := []struct {
		a    [5]int
		want int
	}{
		{[5]int{1, 2, 3, 4, 5}, 15},
		{[5]int{0, 0, 0, 0, 0}, 0},
		{[5]int{-1, -2, -3, -4, -5}, -15},
		{[5]int{100, 0, 0, 0, -100}, 0},
	}
	for _, c := range cases {
		if got := Sum5(c.a); got != c.want {
			t.Errorf("Sum5(%v) = %d, want %d", c.a, got, c.want)
		}
	}
}

func TestMax5(t *testing.T) {
	cases := []struct {
		a    [5]int
		want int
	}{
		{[5]int{1, 5, 3, 2, 4}, 5},
		{[5]int{-1, -5, -3, -2, -4}, -1},
		{[5]int{0, 0, 0, 0, 0}, 0},
		{[5]int{7, 7, 7, 7, 7}, 7},
	}
	for _, c := range cases {
		if got := Max5(c.a); got != c.want {
			t.Errorf("Max5(%v) = %d, want %d", c.a, got, c.want)
		}
	}
}

func TestMin5(t *testing.T) {
	cases := []struct {
		a    [5]int
		want int
	}{
		{[5]int{1, 5, 3, 2, 4}, 1},
		{[5]int{-1, -5, -3, -2, -4}, -5},
		{[5]int{0, 0, 0, 0, 0}, 0},
	}
	for _, c := range cases {
		if got := Min5(c.a); got != c.want {
			t.Errorf("Min5(%v) = %d, want %d", c.a, got, c.want)
		}
	}
}
