package task2

import "testing"

func TestMakeSlice(t *testing.T) {
	cases := []struct {
		length, capacity int
		wantNil          bool
	}{
		{3, 10, false},
		{5, 5, false},
		{0, 0, false},
		{0, 7, false},
		{-1, 5, true},
		{5, 3, true}, // cap < len — паника без проверки
		{-1, -1, true},
	}
	for _, c := range cases {
		got := MakeSlice(c.length, c.capacity)
		if c.wantNil {
			if got != nil {
				t.Errorf("MakeSlice(%d, %d) = %v, want nil", c.length, c.capacity, got)
			}
			continue
		}
		if got == nil {
			t.Errorf("MakeSlice(%d, %d) = nil", c.length, c.capacity)
			continue
		}
		if len(got) != c.length || cap(got) != c.capacity {
			t.Errorf("MakeSlice(%d, %d): len=%d cap=%d", c.length, c.capacity, len(got), cap(got))
		}
		// все элементы — нулевые
		for i, v := range got {
			if v != 0 {
				t.Errorf("MakeSlice(%d, %d)[%d] = %d, want 0", c.length, c.capacity, i, v)
			}
		}
	}
}
