package task2

import (
	"reflect"
	"testing"
)

func TestIdentity(t *testing.T) {
	cases := []struct {
		n    int
		want [][]int
	}{
		{3, [][]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}},
		{1, [][]int{{1}}},
		{0, [][]int{}},
		{-2, [][]int{}},
		{2, [][]int{{1, 0}, {0, 1}}},
	}
	for _, c := range cases {
		if got := Identity(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Identity(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestDiagonal(t *testing.T) {
	m := [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	if got := Diagonal(m); !reflect.DeepEqual(got, []int{1, 5, 9}) {
		t.Errorf("Diagonal = %v", got)
	}
	if got := Diagonal([][]int{{1, 2}, {3}}); got != nil {
		t.Errorf("Diagonal(ragged) = %v, want nil", got)
	}
	if got := Diagonal(nil); got != nil {
		t.Errorf("Diagonal(nil) = %v, want nil", got)
	}
}

func TestTrace(t *testing.T) {
	m := [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	if got := Trace(m); got != 15 {
		t.Errorf("Trace = %d, want 15", got)
	}
	if got := Trace([][]int{{1, 2}, {3}}); got != -1 {
		t.Errorf("Trace(ragged) = %d, want -1", got)
	}
	if got := Trace([][]int{}); got != 0 {
		t.Errorf("Trace(пустая) = %d, want 0", got)
	}
}
