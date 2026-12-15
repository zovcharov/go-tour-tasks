package task5

import (
	"reflect"
	"testing"
)

func TestFlatten(t *testing.T) {
	cases := []struct {
		m    [][]int
		want []int
	}{
		{[][]int{{1, 2}, {3, 4}}, []int{1, 2, 3, 4}},
		{[][]int{{1, 2, 3}}, []int{1, 2, 3}},
		{[][]int{{1}, {2}, {3}}, []int{1, 2, 3}},
		{[][]int{}, []int{}},
		{[][]int{{}, {}}, []int{}},
	}
	for _, c := range cases {
		if got := Flatten(c.m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Flatten(%v) = %v, want %v", c.m, got, c.want)
		}
	}
}

func TestUnflatten(t *testing.T) {
	cases := []struct {
		flat       []int
		rows, cols int
		want       [][]int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, 2, 3, [][]int{{1, 2, 3}, {4, 5, 6}}},
		{[]int{1, 2, 3, 4}, 2, 2, [][]int{{1, 2}, {3, 4}}},
		{[]int{1, 2, 3, 4, 5}, 2, 2, [][]int{{1, 2}, {3, 4}}}, // лишние игнорируются
		{[]int{1, 2, 3}, 2, 2, nil},                            // не хватает
		{[]int{1}, 0, 5, [][]int{}},
		{[]int{1}, 5, 0, [][]int{}},
	}
	for _, c := range cases {
		if got := Unflatten(c.flat, c.rows, c.cols); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Unflatten(%v, %d, %d) = %v, want %v",
				c.flat, c.rows, c.cols, got, c.want)
		}
	}
}

func TestFlattenUnflattenRoundTrip(t *testing.T) {
	m := [][]int{{1, 2, 3}, {4, 5, 6}}
	if got := Unflatten(Flatten(m), 2, 3); !reflect.DeepEqual(got, m) {
		t.Errorf("round trip = %v, want %v", got, m)
	}
}
