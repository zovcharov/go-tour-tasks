package task4

import "testing"

func TestValueOrZero(t *testing.T) {
	x := 42
	if got := ValueOrZero(&x); got != 42 {
		t.Errorf("ValueOrZero(&42) = %d, want 42", got)
	}
	zero := 0
	if got := ValueOrZero(&zero); got != 0 {
		t.Errorf("ValueOrZero(&0) = %d, want 0", got)
	}
	if got := ValueOrZero(nil); got != 0 {
		t.Errorf("ValueOrZero(nil) = %d, want 0", got)
	}
}

func TestValueOrDefault(t *testing.T) {
	x := 7
	if got := ValueOrDefault(&x, 100); got != 7 {
		t.Errorf("ValueOrDefault(&7, 100) = %d, want 7", got)
	}
	if got := ValueOrDefault(nil, 100); got != 100 {
		t.Errorf("ValueOrDefault(nil, 100) = %d, want 100", got)
	}
	if got := ValueOrDefault(nil, -5); got != -5 {
		t.Errorf("ValueOrDefault(nil, -5) = %d, want -5", got)
	}
}
