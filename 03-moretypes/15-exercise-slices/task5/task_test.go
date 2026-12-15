package task5

import (
	"reflect"
	"testing"
)

func TestBorder(t *testing.T) {
	cases := []struct {
		n    int
		want [][]int
	}{
		{4, [][]int{{1, 1, 1, 1}, {1, 0, 0, 1}, {1, 0, 0, 1}, {1, 1, 1, 1}}},
		{3, [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}},
		{2, [][]int{{1, 1}, {1, 1}}},
		{1, [][]int{{1}}},
		{0, [][]int{}},
		{-1, [][]int{}},
	}
	for _, c := range cases {
		if got := Border(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Border(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestBorderCount(t *testing.T) {
	// число единиц на рамке: 4n - 4 для n >= 2
	for _, n := range []int{2, 3, 5, 10} {
		b := Border(n)
		count := 0
		for _, row := range b {
			for _, v := range row {
				count += v
			}
		}
		if want := 4*n - 4; count != want {
			t.Errorf("Border(%d): единиц %d, want %d", n, count, want)
		}
	}
}
