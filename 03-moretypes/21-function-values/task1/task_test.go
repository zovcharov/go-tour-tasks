package task1

import (
	"reflect"
	"testing"
)

func double(x int) int { return x * 2 }
func inc(x int) int    { return x + 1 }
func sq(x int) int     { return x * x }

func TestApply(t *testing.T) {
	cases := []struct {
		f    func(int) int
		x    int
		want int
	}{
		{double, 5, 10},
		{inc, 5, 6},
		{sq, 4, 16},
		{double, 0, 0},
		{inc, -1, 0},
	}
	for _, c := range cases {
		if got := Apply(c.f, c.x); got != c.want {
			t.Errorf("Apply = %d, want %d", got, c.want)
		}
	}
}

func TestTwice(t *testing.T) {
	cases := []struct {
		f    func(int) int
		x    int
		want int
	}{
		{double, 3, 12}, // (3*2)*2
		{inc, 0, 2},
		{sq, 2, 16}, // (2^2)^2
		{double, -2, -8},
	}
	for _, c := range cases {
		if got := Twice(c.f, c.x); got != c.want {
			t.Errorf("Twice = %d, want %d", got, c.want)
		}
	}
}

func TestApplyAll(t *testing.T) {
	fs := []func(int) int{double, inc, sq}
	got := ApplyAll(fs, 3)
	want := []int{6, 4, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ApplyAll = %v, want %v", got, want)
	}
	if got := ApplyAll(nil, 5); len(got) != 0 {
		t.Errorf("ApplyAll(nil) = %v", got)
	}
}
