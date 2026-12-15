package task3

import "testing"

func TestCanAdd(t *testing.T) {
	cases := []struct {
		current int
		want    bool
	}{
		{0, true},
		{99, true},
		{100, false},
		{101, false},
	}
	for _, c := range cases {
		if got := CanAdd(c.current); got != c.want {
			t.Errorf("CanAdd(%d) = %v, want %v", c.current, got, c.want)
		}
	}
}

func TestFreeSlots(t *testing.T) {
	cases := []struct{ current, want int }{
		{0, 100},
		{97, 3},
		{100, 0},
		{150, 0},
	}
	for _, c := range cases {
		if got := FreeSlots(c.current); got != c.want {
			t.Errorf("FreeSlots(%d) = %d, want %d", c.current, got, c.want)
		}
	}
}

func TestIsFull(t *testing.T) {
	cases := []struct {
		current int
		want    bool
	}{
		{99, false},
		{100, true},
		{200, true},
	}
	for _, c := range cases {
		if got := IsFull(c.current); got != c.want {
			t.Errorf("IsFull(%d) = %v, want %v", c.current, got, c.want)
		}
	}
}
