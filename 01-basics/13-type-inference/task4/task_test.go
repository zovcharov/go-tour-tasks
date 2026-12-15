package task4

import "testing"

func TestScaleInt(t *testing.T) {
	cases := []struct{ x, want int }{
		{3, 6},
		{0, 0},
		{-4, -8},
	}
	for _, c := range cases {
		if got := ScaleInt(c.x); got != c.want {
			t.Errorf("ScaleInt(%d) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestScaleFloat(t *testing.T) {
	cases := []struct{ x, want float64 }{
		{1.5, 3},
		{0, 0},
		{-0.25, -0.5},
	}
	for _, c := range cases {
		if got := ScaleFloat(c.x); got != c.want {
			t.Errorf("ScaleFloat(%v) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestMix(t *testing.T) {
	cases := []struct {
		a    int
		b    float64
		want float64
	}{
		{3, 0.5, 1.5},
		{0, 10, 0},
		{-2, 2.5, -5},
		{7, 0.1, 0.7},
	}
	for _, c := range cases {
		got := Mix(c.a, c.b)
		if diff := got - c.want; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("Mix(%d, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
