package task2

import "testing"

func TestCompute(t *testing.T) {
	i, f, s := Compute()
	if i != 42 {
		t.Errorf("i = %d, want 42", i)
	}
	if f != 3.14 {
		t.Errorf("f = %v, want 3.14", f)
	}
	if s != "go" {
		t.Errorf("s = %q, want \"go\"", s)
	}
}
