package task4

import (
	"reflect"
	"testing"
)

func TestPascal(t *testing.T) {
	cases := []struct {
		n    int
		want [][]int
	}{
		{5, [][]int{{1}, {1, 1}, {1, 2, 1}, {1, 3, 3, 1}, {1, 4, 6, 4, 1}}},
		{1, [][]int{{1}}},
		{2, [][]int{{1}, {1, 1}}},
		{0, [][]int{}},
		{-1, [][]int{}},
	}
	for _, c := range cases {
		if got := Pascal(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Pascal(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestPascalRowSums(t *testing.T) {
	// сумма строки k равна 2^k
	p := Pascal(10)
	if len(p) != 10 {
		t.Fatalf("Pascal(10): строк %d, want 10", len(p))
	}
	sum := 1
	for k := 0; k < 10; k++ {
		rowSum := 0
		for _, v := range p[k] {
			rowSum += v
		}
		if rowSum != sum {
			t.Errorf("строка %d: сумма %d, want %d", k, rowSum, sum)
		}
		sum *= 2
	}
}
