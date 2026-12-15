package task3

import "testing"

func TestNanosInSecond(t *testing.T) {
	if got := NanosInSecond(); got != 1_000_000_000 {
		t.Errorf("NanosInSecond() = %d, want 1000000000", got)
	}
}

func TestMillisInSecond(t *testing.T) {
	if got := MillisInSecond(); got != 1000 {
		t.Errorf("MillisInSecond() = %d, want 1000", got)
	}
}

func TestNanosIn(t *testing.T) {
	cases := []struct{ millis, want int64 }{
		{0, 0},
		{1, 1_000_000},
		{1000, 1_000_000_000},
		{250, 250_000_000},
	}
	for _, c := range cases {
		if got := NanosIn(c.millis); got != c.want {
			t.Errorf("NanosIn(%d) = %d, want %d", c.millis, got, c.want)
		}
	}
}
