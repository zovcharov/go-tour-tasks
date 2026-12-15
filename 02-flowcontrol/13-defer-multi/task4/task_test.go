package task4

import "testing"

func TestTransform(t *testing.T) {
	if got := Transform(); got != 22 {
		t.Errorf("Transform() = %d, want 22", got)
	}
}
