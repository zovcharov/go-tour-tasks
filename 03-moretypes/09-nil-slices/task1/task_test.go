package task1

import "testing"

func TestNilSlice(t *testing.T) {
	s := NilSlice()
	if s != nil {
		t.Errorf("NilSlice() = %v, want nil", s)
	}
	if len(s) != 0 {
		t.Errorf("len(NilSlice()) = %d", len(s))
	}
}

func TestIsNil(t *testing.T) {
	var nilSlice []int
	empty := []int{}
	full := []int{1}
	cases := []struct {
		s    []int
		want bool
	}{
		{nilSlice, true},
		{nil, true},
		{empty, false},
		{full, false},
	}
	for _, c := range cases {
		if got := IsNil(c.s); got != c.want {
			t.Errorf("IsNil = %v, want %v", got, c.want)
		}
	}
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		s    []int
		want bool
	}{
		{nil, true},
		{[]int{}, true},
		{make([]int, 0, 5), true},
		{[]int{1}, false},
	}
	for _, c := range cases {
		if got := IsEmpty(c.s); got != c.want {
			t.Errorf("IsEmpty = %v, want %v", got, c.want)
		}
	}
}
