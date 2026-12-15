package task5

import "testing"

func TestConstIntDiv(t *testing.T) {
	if got := ConstIntDiv(); got != 3 {
		t.Errorf("ConstIntDiv() = %d, want 3", got)
	}
}

func TestConstFloatDiv(t *testing.T) {
	if got := ConstFloatDiv(); got != 3.5 {
		t.Errorf("ConstFloatDiv() = %v, want 3.5", got)
	}
}

func TestConstShift(t *testing.T) {
	if got := ConstShift(); got != 1024 {
		t.Errorf("ConstShift() = %d, want 1024", got)
	}
}

func TestConstHex(t *testing.T) {
	if got := ConstHex(); got != 255 {
		t.Errorf("ConstHex() = %d, want 255", got)
	}
}
