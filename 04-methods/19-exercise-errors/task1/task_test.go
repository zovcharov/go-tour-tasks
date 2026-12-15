package task1

import (
	"math"
	"testing"
)

func TestSqrtValid(t *testing.T) {
	cases := []struct{ x, want float64 }{
		{0, 0},
		{1, 1},
		{4, 2},
		{2, math.Sqrt2},
		{100, 10},
	}
	for _, c := range cases {
		got, err := Sqrt(c.x)
		if err != nil {
			t.Errorf("Sqrt(%v) err = %v", c.x, err)
		}
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Sqrt(%v) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestSqrtNegative(t *testing.T) {
	cases := []struct {
		x    float64
		want string
	}{
		{-2, "cannot Sqrt negative number: -2"},
		{-1, "cannot Sqrt negative number: -1"},
		{-0.5, "cannot Sqrt negative number: -0.5"},
	}
	for _, c := range cases {
		_, err := Sqrt(c.x)
		if err == nil {
			t.Errorf("Sqrt(%v) не вернул ошибку", c.x)
			continue
		}
		if err.Error() != c.want {
			t.Errorf("Error() = %q, want %q", err.Error(), c.want)
		}
		// ошибка имеет тип ErrNegativeSqrt
		if _, ok := err.(ErrNegativeSqrt); !ok {
			t.Errorf("тип ошибки = %T, want ErrNegativeSqrt", err)
		}
	}
}
