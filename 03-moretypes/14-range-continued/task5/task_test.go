package task5

import (
	"testing"
)

func TestBestRow(t *testing.T) {
	cases := []struct {
		m    [][]int
		want int
	}{
		{[][]int{{1, 2}, {5, 5}, {0, 0}}, 1},
		{[][]int{{10}, {1, 2, 3}, {7}}, 0}, // суммы 10, 6, 7 — максимум в строке 0
		{[][]int{{1, 1}, {2, 0}}, 0},       // равные суммы — первая
		{[][]int{}, -1},
		{nil, -1},
		{[][]int{{-5}, {-1}}, 1},
	}
	for _, c := range cases {
		if got := BestRow(c.m); got != c.want {
			t.Errorf("BestRow(%v) = %d, want %d", c.m, got, c.want)
		}
	}
}

func TestRowAverage(t *testing.T) {
	cases := []struct {
		m    [][]int
		want []float64
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []float64{2, 5}},
		{[][]int{{1, 2}, {}}, []float64{1.5, 0}},
		{[][]int{}, []float64{}},
		{[][]int{{10}}, []float64{10}},
	}
	for _, c := range cases {
		got := RowAverage(c.m)
		if len(got) != len(c.want) {
			t.Errorf("RowAverage(%v) = %v, want %v", c.m, got, c.want)
			continue
		}
		for i := range got {
			if diff := got[i] - c.want[i]; diff > 1e-9 || diff < -1e-9 {
				t.Errorf("RowAverage(%v)[%d] = %v, want %v", c.m, i, got[i], c.want[i])
			}
		}
	}
}
