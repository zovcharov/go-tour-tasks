package task2

import (
	"reflect"
	"testing"
)

func TestCheckerboard(t *testing.T) {
	cases := []struct {
		n    int
		want [][]int
	}{
		{3, [][]int{{1, 0, 1}, {0, 1, 0}, {1, 0, 1}}},
		{2, [][]int{{1, 0}, {0, 1}}},
		{1, [][]int{{1}}},
		{0, [][]int{}},
		{-2, [][]int{}},
	}
	for _, c := range cases {
		if got := Checkerboard(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Checkerboard(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestCheckerboardPattern(t *testing.T) {
	b := Checkerboard(8)
	if len(b) != 8 {
		t.Fatalf("Checkerboard(8): строк %d, want 8", len(b))
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			want := (x + y) % 2
			if want == 0 {
				want = 1
			} else {
				want = 0
			}
			if b[y][x] != want {
				t.Errorf("b[%d][%d] = %d, want %d", y, x, b[y][x], want)
			}
		}
	}
}
