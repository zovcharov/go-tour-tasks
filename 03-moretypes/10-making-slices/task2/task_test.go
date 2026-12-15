package task2

import (
	"reflect"
	"testing"
)

func TestSquares(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{4, []int{0, 1, 4, 9}},
		{1, []int{0}},
		{0, []int{}},
		{-1, []int{}},
		{5, []int{0, 1, 4, 9, 16}},
	}
	for _, c := range cases {
		if got := Squares(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Squares(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestEvens(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{4, []int{0, 2, 4, 6}},
		{1, []int{0}},
		{0, []int{}},
		{-1, []int{}},
	}
	for _, c := range cases {
		if got := Evens(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Evens(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestPowers2(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{5, []int{1, 2, 4, 8, 16}},
		{1, []int{1}},
		{0, []int{}},
	}
	for _, c := range cases {
		if got := Powers2(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Powers2(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}
