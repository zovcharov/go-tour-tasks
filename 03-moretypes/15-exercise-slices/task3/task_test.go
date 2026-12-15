package task3

import (
	"reflect"
	"testing"
)

func TestMultiplicationTable(t *testing.T) {
	cases := []struct {
		n    int
		want [][]int
	}{
		{3, [][]int{{1, 2, 3}, {2, 4, 6}, {3, 6, 9}}},
		{1, [][]int{{1}}},
		{0, [][]int{}},
		{-1, [][]int{}},
		{2, [][]int{{1, 2}, {2, 4}}},
	}
	for _, c := range cases {
		if got := MultiplicationTable(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("MultiplicationTable(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestMultiplicationTableSymmetric(t *testing.T) {
	m := MultiplicationTable(10)
	if len(m) != 10 {
		t.Fatalf("MultiplicationTable(10): строк %d, want 10", len(m))
	}
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			if m[i][j] != m[j][i] {
				t.Errorf("m[%d][%d] != m[%d][%d]", i, j, j, i)
			}
			if m[i][j] != (i+1)*(j+1) {
				t.Errorf("m[%d][%d] = %d", i, j, m[i][j])
			}
		}
	}
}
