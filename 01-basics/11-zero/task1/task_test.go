package task1

import "testing"

func TestZeroValues(t *testing.T) {
	i, f, b, s := ZeroValues()
	if i != 0 {
		t.Errorf("int: получили %d, want 0", i)
	}
	if f != 0.0 {
		t.Errorf("float64: получили %v, want 0.0", f)
	}
	if b != false {
		t.Errorf("bool: получили %v, want false", b)
	}
	if s != "" {
		t.Errorf("string: получили %q, want \"\"", s)
	}
}
