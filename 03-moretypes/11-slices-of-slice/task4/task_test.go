package task4

import (
	"reflect"
	"testing"
)

func TestTranspose(t *testing.T) {
	cases := []struct {
		m    [][]int
		want [][]int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, [][]int{{1, 4}, {2, 5}, {3, 6}}},
		{[][]int{{1, 2}, {3, 4}}, [][]int{{1, 3}, {2, 4}}},
		{[][]int{{1}}, [][]int{{1}}},
		{[][]int{{1, 2, 3}}, [][]int{{1}, {2}, {3}}},
		{[][]int{{1}, {2}, {3}}, [][]int{{1, 2, 3}}},
		{[][]int{}, [][]int{}},
	}
	for _, c := range cases {
		if got := Transpose(c.m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Transpose(%v) = %v, want %v", c.m, got, c.want)
		}
	}
}

func TestTransposeRagged(t *testing.T) {
	if got := Transpose([][]int{{1, 2}, {3}}); got != nil {
		t.Errorf("Transpose(ragged) = %v, want nil", got)
	}
}

func TestTransposeTwice(t *testing.T) {
	m := [][]int{{1, 2, 3}, {4, 5, 6}}
	if got := Transpose(Transpose(m)); !reflect.DeepEqual(got, m) {
		t.Errorf("Transpose(Transpose(m)) = %v, want %v", got, m)
	}
}
