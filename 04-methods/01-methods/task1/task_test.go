package task1

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestFahrenheit(t *testing.T) {
	cases := []struct {
		c    Celsius
		want float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
		{37, 98.6},
	}
	for _, c := range cases {
		if got := c.c.Fahrenheit(); !almostEqual(got, c.want) {
			t.Errorf("%v.Fahrenheit() = %v, want %v", c.c, got, c.want)
		}
	}
}

func TestKelvin(t *testing.T) {
	cases := []struct {
		c    Celsius
		want float64
	}{
		{0, 273.15},
		{100, 373.15},
		{-273.15, 0},
	}
	for _, c := range cases {
		if got := c.c.Kelvin(); !almostEqual(got, c.want) {
			t.Errorf("%v.Kelvin() = %v, want %v", c.c, got, c.want)
		}
	}
}

func TestIsFreezingBoiling(t *testing.T) {
	cases := []struct {
		c        Celsius
		freezing bool
		boiling  bool
	}{
		{-10, true, false},
		{0, true, false},
		{50, false, false},
		{100, false, true},
		{150, false, true},
	}
	for _, c := range cases {
		if got := c.c.IsFreezing(); got != c.freezing {
			t.Errorf("%v.IsFreezing() = %v, want %v", c.c, got, c.freezing)
		}
		if got := c.c.IsBoiling(); got != c.boiling {
			t.Errorf("%v.IsBoiling() = %v, want %v", c.c, got, c.boiling)
		}
	}
}
