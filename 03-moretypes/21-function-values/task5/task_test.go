package task5

import (
	"reflect"
	"testing"
)

func TestSortWith(t *testing.T) {
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	cases := []struct {
		less func(a, b int) bool
		want []int
	}{
		{Asc(), []int{1, 1, 2, 3, 4, 5, 6, 9}},
		{Desc(), []int{9, 6, 5, 4, 3, 2, 1, 1}},
		{ByAbs(), []int{1, 1, 2, 3, 4, 5, 6, 9}},
	}
	for i, c := range cases {
		got := SortWith(nums, c.less)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("случай %d: SortWith = %v, want %v", i, got, c.want)
		}
	}
	// вход не изменился
	if !reflect.DeepEqual(nums, []int{3, 1, 4, 1, 5, 9, 2, 6}) {
		t.Errorf("вход изменился: %v", nums)
	}
}

func TestByAbsNegative(t *testing.T) {
	nums := []int{-5, 3, -1, 4, -2}
	got := SortWith(nums, ByAbs())
	want := []int{-1, -2, 3, 4, -5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ByAbs = %v, want %v", got, want)
	}
}

func TestSortWithEmpty(t *testing.T) {
	if got := SortWith(nil, Asc()); len(got) != 0 {
		t.Errorf("SortWith(nil) = %v", got)
	}
	one := []int{7}
	if got := SortWith(one, Desc()); !reflect.DeepEqual(got, []int{7}) {
		t.Errorf("SortWith([7]) = %v", got)
	}
}
