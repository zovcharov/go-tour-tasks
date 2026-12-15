package task2

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestBMI(t *testing.T) {
	cases := []struct{ w, h, want float64 }{
		{70, 1.75, 70 / (1.75 * 1.75)},
		{0, 1.8, 0},
		{100, 2, 25},
	}
	for _, c := range cases {
		if got := BMI(c.w, c.h); !almostEqual(got, c.want) {
			t.Errorf("BMI(%v, %v) = %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

func TestBMICategory(t *testing.T) {
	cases := []struct {
		bmi  float64
		want string
	}{
		{15, "underweight"},
		{18.4, "underweight"},
		{18.5, "normal"},
		{24.9, "normal"},
		{25, "overweight"},
		{29.9, "overweight"},
		{30, "obese"},
		{45, "obese"},
	}
	for _, c := range cases {
		if got := BMICategory(c.bmi); got != c.want {
			t.Errorf("BMICategory(%v) = %q, want %q", c.bmi, got, c.want)
		}
	}
}
