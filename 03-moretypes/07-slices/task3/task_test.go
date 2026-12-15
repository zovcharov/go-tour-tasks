package task3

import (
	"reflect"
	"testing"
)

func TestReversed(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{1}, []int{1}},
		{[]int{}, []int{}},
		{[]int{1, 2}, []int{2, 1}},
	}
	for _, c := range cases {
		if got := Reversed(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Reversed(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestReversedDoesNotMutate(t *testing.T) {
	in := []int{1, 2, 3}
	out := Reversed(in)
	if !reflect.DeepEqual(in, []int{1, 2, 3}) {
		t.Errorf("входной слайс изменился: %v", in)
	}
	out[0] = 999
	if in[2] == 999 {
		t.Error("результат разделяет память с входом")
	}
}

func TestReverseInPlace(t *testing.T) {
	nums := []int{1, 2, 3, 4}
	ReverseInPlace(nums)
	if !reflect.DeepEqual(nums, []int{4, 3, 2, 1}) {
		t.Errorf("ReverseInPlace: %v", nums)
	}
	empty := []int{}
	ReverseInPlace(empty)
}
