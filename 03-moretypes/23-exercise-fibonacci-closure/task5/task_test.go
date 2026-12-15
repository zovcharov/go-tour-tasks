package task5

import (
	"reflect"
	"testing"
)

func TestEvenFibonacci(t *testing.T) {
	cases := []struct {
		limit int
		want  []int
	}{
		{100, []int{0, 2, 8, 34}},
		{0, []int{}},
		{-5, []int{}},
		{1, []int{0}},
		{2, []int{0, 2}},
		{1000, []int{0, 2, 8, 34, 144, 610}},
	}
	for _, c := range cases {
		if got := EvenFibonacci(c.limit); !reflect.DeepEqual(got, c.want) {
			t.Errorf("EvenFibonacci(%d) = %v, want %v", c.limit, got, c.want)
		}
	}
}

func TestSumEvenFibonacci(t *testing.T) {
	cases := []struct {
		limit int
		want  int
	}{
		{100, 44},  // 0+2+8+34
		{0, 0},
		{-1, 0},
		{1000, 798}, // 0+2+8+34+144+610
		{2, 2},
	}
	for _, c := range cases {
		if got := SumEvenFibonacci(c.limit); got != c.want {
			t.Errorf("SumEvenFibonacci(%d) = %d, want %d", c.limit, got, c.want)
		}
	}
}

func TestEvenFibAreFib(t *testing.T) {
	// все возвращённые числа действительно чётные и возрастают
	got := EvenFibonacci(10000)
	for i, v := range got {
		if v%2 != 0 {
			t.Errorf("%d нечётное", v)
		}
		if i > 0 && v <= got[i-1] {
			t.Errorf("не возрастает: %v", got)
		}
	}
}
