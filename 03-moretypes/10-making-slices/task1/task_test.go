package task1

import (
	"reflect"
	"testing"
)

func TestZeroSlice(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{3, []int{0, 0, 0}},
		{0, []int{}},
		{-1, []int{}},
		{1, []int{0}},
	}
	for _, c := range cases {
		if got := ZeroSlice(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ZeroSlice(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestFilledSlice(t *testing.T) {
	cases := []struct {
		n    int
		v    int
		want []int
	}{
		{3, 7, []int{7, 7, 7}},
		{2, 0, []int{0, 0}},
		{0, 5, []int{}},
		{-2, 5, []int{}},
		{1, -1, []int{-1}},
	}
	for _, c := range cases {
		if got := FilledSlice(c.n, c.v); !reflect.DeepEqual(got, c.want) {
			t.Errorf("FilledSlice(%d, %d) = %v, want %v", c.n, c.v, got, c.want)
		}
	}
}

func TestRangeSlice(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{5, []int{0, 1, 2, 3, 4}},
		{1, []int{0}},
		{0, []int{}},
		{-3, []int{}},
	}
	for _, c := range cases {
		if got := RangeSlice(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("RangeSlice(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
