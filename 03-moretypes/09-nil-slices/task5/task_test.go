package task5

import "testing"

func TestOrEmptyNil(t *testing.T) {
	got := OrEmpty(nil)
	if got == nil {
		t.Error("OrEmpty(nil) = nil, want не-nil пустой слайс")
	}
	if len(got) != 0 {
		t.Errorf("len = %d", len(got))
	}
}

func TestOrEmptyNonNil(t *testing.T) {
	in := []int{1, 2}
	got := OrEmpty(in)
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("OrEmpty = %v", got)
	}
	empty := []int{}
	if got := OrEmpty(empty); got == nil {
		t.Error("OrEmpty([]int{}) вернул nil")
	}
}
