package task1

import (
	"math"
	"testing"
)

func TestBigInt64(t *testing.T) {
	want := int64(1) << 62
	if got := BigInt64(); got != want {
		t.Errorf("BigInt64() = %d, want %d", got, want)
	}
}

func TestMaxUint64(t *testing.T) {
	if got := MaxUint64(); got != math.MaxUint64 {
		t.Errorf("MaxUint64() = %d, want %d", got, uint64(math.MaxUint64))
	}
}
