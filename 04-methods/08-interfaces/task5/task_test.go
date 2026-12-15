package task5

import (
	"reflect"
	"testing"
)

func TestSortWith(t *testing.T) {
	nums := []int{5, 2, 9, 1, 7}
	cases := []struct {
		cmp  Comparator
		want []int
	}{
		{Ascending{}, []int{1, 2, 5, 7, 9}},
		{Descending{}, []int{9, 7, 5, 2, 1}},
	}
	for _, c := range cases {
		if got := SortWith(nums, c.cmp); !reflect.DeepEqual(got, c.want) {
			t.Errorf("SortWith = %v, want %v", got, c.want)
		}
	}
	// вход не изменился
	if !reflect.DeepEqual(nums, []int{5, 2, 9, 1, 7}) {
		t.Errorf("вход изменился: %v", nums)
	}
}

func TestByMod3(t *testing.T) {
	nums := []int{5, 2, 9, 1, 7, 3}
	got := SortWith(nums, ByMod3{})
	// остатки: 2(2), 9(0), 1(1), 7(1), 3(0), 5(2) -> по остатку: 9,3 (0); 1,7 (1); 5,2 (2)
	want := []int{3, 9, 1, 7, 2, 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ByMod3 = %v, want %v", got, want)
	}
}

func TestIsSorted(t *testing.T) {
	cases := []struct {
		nums []int
		cmp  Comparator
		want bool
	}{
		{[]int{1, 2, 3}, Ascending{}, true},
		{[]int{3, 2, 1}, Ascending{}, false},
		{[]int{3, 2, 1}, Descending{}, true},
		{[]int{}, Ascending{}, true},
		{nil, Ascending{}, true},
		{[]int{5}, Ascending{}, true},
		{[]int{1, 1, 2}, Ascending{}, true},
	}
	for _, c := range cases {
		if got := IsSorted(c.nums, c.cmp); got != c.want {
			t.Errorf("IsSorted(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}
