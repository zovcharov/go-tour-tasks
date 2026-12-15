package task5

import "testing"

func TestZeros(t *testing.T) {
	if got := ZeroByte(); got != 0 {
		t.Errorf("ZeroByte() = %d, want 0", got)
	}
	if got := ZeroRune(); got != 0 {
		t.Errorf("ZeroRune() = %d, want 0", got)
	}
	if got := ZeroUint(); got != 0 {
		t.Errorf("ZeroUint() = %d, want 0", got)
	}
	if got := ZeroUint64(); got != 0 {
		t.Errorf("ZeroUint64() = %d, want 0", got)
	}
	if got := ZeroInt64(); got != 0 {
		t.Errorf("ZeroInt64() = %d, want 0", got)
	}
}
