package task3

import (
	"math"
	"testing"
)

func TestTruncateTo32(t *testing.T) {
	cases := []struct {
		x    int64
		want int32
	}{
		{100, 100},
		{0, 0},
		{-100, -100},
		{math.MaxInt32, math.MaxInt32},
		{math.MaxInt32 + 1, math.MinInt32},
		{math.MinInt32 - 1, math.MaxInt32},
		{1 << 32, 0},
		{(1 << 32) + 5, 5},
	}
	for _, c := range cases {
		if got := TruncateTo32(c.x); got != c.want {
			t.Errorf("TruncateTo32(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestTruncateTo8(t *testing.T) {
	cases := []struct {
		x    int
		want byte
	}{
		{0, 0},
		{255, 255},
		{256, 0},
		{257, 1},
		{-1, 255},
		{-2, 254},
		{511, 255},
		{512, 0},
	}
	for _, c := range cases {
		if got := TruncateTo8(c.x); got != c.want {
			t.Errorf("TruncateTo8(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}
