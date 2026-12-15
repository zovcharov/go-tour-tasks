package task3

import (
	"reflect"
	"testing"
)

func TestNewBuffer(t *testing.T) {
	cases := []struct {
		size, extra int
		wantNil     bool
	}{
		{3, 5, false},
		{0, 0, false},
		{5, -2, false}, // extra -> 0
		{-1, 5, true},
	}
	for _, c := range cases {
		got := NewBuffer(c.size, c.extra)
		if c.wantNil {
			if got != nil {
				t.Errorf("NewBuffer(%d, %d) = %v, want nil", c.size, c.extra, got)
			}
			continue
		}
		wantCap := c.size
		if c.extra > 0 {
			wantCap += c.extra
		}
		if len(got) != c.size || cap(got) != wantCap {
			t.Errorf("NewBuffer(%d, %d): len=%d cap=%d, want %d/%d",
				c.size, c.extra, len(got), cap(got), c.size, wantCap)
		}
	}
}

func TestFill(t *testing.T) {
	s := make([]int, 3)
	Fill(s, 9)
	if !reflect.DeepEqual(s, []int{9, 9, 9}) {
		t.Errorf("Fill = %v", s)
	}
	Fill(nil, 1) // не должно паниковать
	empty := []int{}
	Fill(empty, 1)
	if len(empty) != 0 {
		t.Errorf("Fill пустого изменил длину: %d", len(empty))
	}
}
