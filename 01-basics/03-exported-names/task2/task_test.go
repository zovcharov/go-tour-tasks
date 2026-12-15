package task2_test

import (
	"math"
	"testing"

	"gotour/01-basics/03-exported-names/task2"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := []struct{ c, want float64 }{
		{0, 32},
		{100, 212},
		{-40, -40},
		{37, 98.6},
		{-273.15, -459.67},
	}
	for _, c := range cases {
		if got := task2.CelsiusToFahrenheit(c.c); !almostEqual(got, c.want) {
			t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", c.c, got, c.want)
		}
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	cases := []struct{ f, want float64 }{
		{32, 0},
		{212, 100},
		{-40, -40},
		{98.6, 37},
	}
	for _, c := range cases {
		if got := task2.FahrenheitToCelsius(c.f); !almostEqual(got, c.want) {
			t.Errorf("FahrenheitToCelsius(%v) = %v, want %v", c.f, got, c.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, c := range []float64{-100, -40, 0, 21.5, 36.6, 100} {
		got := task2.FahrenheitToCelsius(task2.CelsiusToFahrenheit(c))
		if !almostEqual(got, c) {
			t.Errorf("round trip для %v: получили %v", c, got)
		}
	}
}
