package task2

import "testing"

func TestContains(t *testing.T) {
	nums := []int{4, 8, 15, 16, 23, 42}
	if !Contains(nums, 15) {
		t.Error("Contains(15) = false")
	}
	if Contains(nums, 7) {
		t.Error("Contains(7) = true")
	}
	if Contains(nil, 1) {
		t.Error("Contains(nil) = true")
	}
}

func TestIndexOf(t *testing.T) {
	nums := []int{4, 8, 15, 8, 42}
	cases := []struct {
		x    int
		want int
	}{
		{4, 0},
		{8, 1},
		{42, 4},
		{7, -1},
	}
	for _, c := range cases {
		if got := IndexOf(nums, c.x); got != c.want {
			t.Errorf("IndexOf(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestFindMaxMin(t *testing.T) {
	nums := []int{3, -7, 10, 0, 5}
	max, ok := FindMax(nums)
	if !ok || max != 10 {
		t.Errorf("FindMax = (%d, %v)", max, ok)
	}
	min, ok := FindMin(nums)
	if !ok || min != -7 {
		t.Errorf("FindMin = (%d, %v)", min, ok)
	}
	if _, ok := FindMax(nil); ok {
		t.Error("FindMax(nil) ok = true")
	}
	if _, ok := FindMin([]int{}); ok {
		t.Error("FindMin пустого ok = true")
	}
	single := []int{-5}
	if max, _ := FindMax(single); max != -5 {
		t.Errorf("FindMax одного = %d", max)
	}
	if min, _ := FindMin(single); min != -5 {
		t.Errorf("FindMin одного = %d", min)
	}
}
