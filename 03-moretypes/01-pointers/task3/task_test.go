package task3

import "testing"

func TestIncrement(t *testing.T) {
	x := 0
	Increment(&x)
	if x != 1 {
		t.Errorf("после Increment: x = %d, want 1", x)
	}
	Increment(&x)
	Increment(&x)
	if x != 3 {
		t.Errorf("после трёх Increment: x = %d, want 3", x)
	}
}

func TestReset(t *testing.T) {
	x := 99
	Reset(&x)
	if x != 0 {
		t.Errorf("после Reset: x = %d, want 0", x)
	}
}

func TestNilSafety(t *testing.T) {
	Increment(nil)
	Reset(nil)
}
