package task3

import (
	"reflect"
	"testing"
)

func TestRowSums(t *testing.T) {
	cases := []struct {
		m    [][]int
		want []int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []int{6, 15}},
		{[][]int{{1}, {2}, {3}}, []int{1, 2, 3}},
		{[][]int{{}}, []int{0}},
		{[][]int{}, []int{}},
		{[][]int{{1, 2}, {3}}, []int{3, 3}}, // ragged для RowSums ок
	}
	for _, c := range cases {
		if got := RowSums(c.m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("RowSums(%v) = %v, want %v", c.m, got, c.want)
		}
	}
}

func TestColSums(t *testing.T) {
	cases := []struct {
		m    [][]int
		want []int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []int{5, 7, 9}},
		{[][]int{{1}, {2}, {3}}, []int{6}},
		{[][]int{}, []int{}},
	}
	for _, c := range cases {
		if got := ColSums(c.m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ColSums(%v) = %v, want %v", c.m, got, c.want)
		}
	}
	if got := ColSums([][]int{{1, 2}, {3}}); got != nil {
		t.Errorf("ColSums(ragged) = %v, want nil", got)
	}
}

func TestTotal(t *testing.T) {
	cases := []struct {
		m    [][]int
		want int
	}{
		{[][]int{{1, 2}, {3, 4}}, 10},
		{[][]int{}, 0},
		{[][]int{{}}, 0},
		{[][]int{{-1, 1}}, 0},
		{[][]int{{1, 2}, {3}}, 6},
	}
	for _, c := range cases {
		if got := Total(c.m); got != c.want {
			t.Errorf("Total(%v) = %d, want %d", c.m, got, c.want)
		}
	}
}
