package task3

import (
	"reflect"
	"testing"
)

func TestMap(t *testing.T) {
	double := func(x int) int { return x * 2 }
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3}, []int{2, 4, 6}},
		{nil, []int{}},
		{[]int{0}, []int{0}},
	}
	for _, c := range cases {
		if got := Map(c.nums, double); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Map = %v, want %v", got, c.want)
		}
	}
}

func TestFilter(t *testing.T) {
	even := func(x int) bool { return x%2 == 0 }
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3, 4}, []int{2, 4}},
		{[]int{1, 3, 5}, []int{}},
		{nil, []int{}},
		{[]int{2}, []int{2}},
	}
	for _, c := range cases {
		if got := Filter(c.nums, even); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Filter = %v, want %v", got, c.want)
		}
	}
}

func TestReduce(t *testing.T) {
	sum := func(acc, x int) int { return acc + x }
	mul := func(acc, x int) int { return acc * x }
	cases := []struct {
		nums []int
		f    func(int, int) int
		init int
		want int
	}{
		{[]int{1, 2, 3}, sum, 0, 6},
		{[]int{1, 2, 3}, mul, 1, 6},
		{nil, sum, 42, 42},
		{[]int{5}, sum, 10, 15},
		{[]int{2, 3}, mul, 0, 0},
	}
	for _, c := range cases {
		if got := Reduce(c.nums, c.f, c.init); got != c.want {
			t.Errorf("Reduce = %d, want %d", got, c.want)
		}
	}
}

func TestComposition(t *testing.T) {
	// сумма квадратов чётных чисел
	nums := []int{1, 2, 3, 4}
	even := func(x int) bool { return x%2 == 0 }
	sq := func(x int) int { return x * x }
	sum := func(acc, x int) int { return acc + x }
	got := Reduce(Map(Filter(nums, even), sq), sum, 0)
	if got != 20 { // 4 + 16
		t.Errorf("композиция = %d, want 20", got)
	}
}
