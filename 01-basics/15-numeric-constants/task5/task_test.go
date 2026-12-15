package task5

import "testing"

func TestPowersOfTwo(t *testing.T) {
	a, b, c := PowersOfTwo()
	if a != 1024 {
		t.Errorf("1<<10 = %d, want 1024", a)
	}
	if b != 1048576 {
		t.Errorf("1<<20 = %d, want 1048576", b)
	}
	if c != 1073741824 {
		t.Errorf("1<<30 = %d, want 1073741824", c)
	}
}

func TestBigMultiplication(t *testing.T) {
	if got := BigMultiplication(); got != 1_000_000_000_000 {
		t.Errorf("BigMultiplication() = %d, want 1000000000000", got)
	}
}

func TestPreciseThird(t *testing.T) {
	// константное 1.0/3.0 округляется до ближайшего float64
	want := 1.0 / 3.0
	if got := PreciseThird(); got != want {
		t.Errorf("PreciseThird() = %v, want %v", got, want)
	}
}
