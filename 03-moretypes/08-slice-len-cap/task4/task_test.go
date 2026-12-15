package task4

import (
	"reflect"
	"testing"
)

func TestExtend(t *testing.T) {
	s := make([]int, 3, 5)
	full := s[:cap(s)]
	full[3], full[4] = 10, 20
	got := Extend(s)
	if len(got) != 5 {
		t.Fatalf("len(Extend) = %d, want 5", len(got))
	}
	if !reflect.DeepEqual(got, []int{0, 0, 0, 10, 20}) {
		t.Errorf("Extend = %v", got)
	}
}

func TestExtendFull(t *testing.T) {
	s := []int{1, 2, 3}
	got := Extend(s)
	if !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("Extend = %v", got)
	}
}

func TestExtendNil(t *testing.T) {
	if got := Extend(nil); len(got) != 0 {
		t.Errorf("Extend(nil) = %v", got)
	}
}

func TestExtendZeroCap(t *testing.T) {
	s := make([]int, 0, 4)
	if got := Extend(s); len(got) != 4 || cap(got) != 4 {
		t.Errorf("Extend = len %d cap %d, want 4/4", len(got), cap(got))
	}
}
