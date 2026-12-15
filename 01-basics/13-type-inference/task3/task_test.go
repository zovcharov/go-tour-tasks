package task3

import "testing"

func TestDoubleIt(t *testing.T) {
	cases := []struct{ x, want float32 }{
		{1, 2},
		{0, 0},
		{-1.5, -3},
		{0.5, 1},
		{100, 200},
	}
	for _, c := range cases {
		if got := DoubleIt(c.x); got != c.want {
			t.Errorf("DoubleIt(%v) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestToFloat64(t *testing.T) {
	cases := []struct {
		x    float32
		want float64
	}{
		{1, 1},
		{0, 0},
		{-2, -2},
		{0.5, 0.5},
	}
	for _, c := range cases {
		if got := ToFloat64(c.x); got != c.want {
			t.Errorf("ToFloat64(%v) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestFloat32Precision(t *testing.T) {
	// float32(0.1) точно не равен float64(0.1) — это особенность типа
	got := ToFloat64(0.1)
	if got == 0.1 {
		t.Log("неожиданно: float32(0.1) совпал с float64(0.1)")
	}
	if got < 0.1000000014 || got > 0.1000000016 {
		t.Errorf("ToFloat64(0.1f) = %v, ожидалось ~0.10000000149", got)
	}
}
