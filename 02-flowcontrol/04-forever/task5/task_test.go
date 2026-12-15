package task5

import (
	"math"
	"testing"
)

func TestApproxE(t *testing.T) {
	if got := ApproxE(0); got != 0 {
		t.Errorf("ApproxE(0) = %v, want 0", got)
	}
	if got := ApproxE(-3); got != 0 {
		t.Errorf("ApproxE(-3) = %v, want 0", got)
	}
	if got := ApproxE(1); got != 1 {
		t.Errorf("ApproxE(1) = %v, want 1", got)
	}
	if got := ApproxE(2); got != 2 {
		t.Errorf("ApproxE(2) = %v, want 2", got)
	}
	if got := ApproxE(3); got != 2.5 {
		t.Errorf("ApproxE(3) = %v, want 2.5", got)
	}
}

func TestApproxEConverges(t *testing.T) {
	got := ApproxE(20)
	if math.Abs(got-math.E) > 1e-10 {
		t.Errorf("ApproxE(20) = %v, want ~%v", got, math.E)
	}
}
