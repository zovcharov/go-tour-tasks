package task5

import (
	"reflect"
	"testing"
)

func TestCopySlice(t *testing.T) {
	src := []int{1, 2, 3}
	got := CopySlice(src)
	if !reflect.DeepEqual(got, src) {
		t.Errorf("CopySlice = %v, want %v", got, src)
	}
	got[0] = 999
	if src[0] != 1 {
		t.Error("копия разделяет память с оригиналом")
	}
}

func TestCopySliceNil(t *testing.T) {
	if got := CopySlice(nil); len(got) != 0 {
		t.Errorf("CopySlice(nil) = %v", got)
	}
}

func TestCopyN(t *testing.T) {
	src := []int{1, 2, 3, 4, 5}
	cases := []struct {
		n    int
		want []int
	}{
		{2, []int{1, 2}},
		{0, []int{}},
		{-1, []int{}},
		{5, []int{1, 2, 3, 4, 5}},
		{100, []int{1, 2, 3, 4, 5}},
	}
	for _, c := range cases {
		got := CopyN(src, c.n)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("CopyN(%d) = %v, want %v", c.n, got, c.want)
		}
		if len(got) > 0 {
			got[0] = 999
			if src[0] != 1 {
				t.Error("копия разделяет память с оригиналом")
			}
			src[0] = 1
		}
	}
}
