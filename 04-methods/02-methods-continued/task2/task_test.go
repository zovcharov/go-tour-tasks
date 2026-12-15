package task2

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestMiles(t *testing.T) {
	cases := []struct {
		km   Kilometers
		want Miles
	}{
		{1, 0.621371},
		{0, 0},
		{10, 6.21371},
		{-5, -3.106855},
	}
	for _, c := range cases {
		if got := c.km.Miles(); !almostEqual(float64(got), float64(c.want)) {
			t.Errorf("(%v km).Miles() = %v", c.km, got)
		}
	}
}

func TestKilometers(t *testing.T) {
	cases := []struct {
		m    Miles
		want Kilometers
	}{
		{1, 1.609344},
		{0, 0},
		{100, 160.9344},
	}
	for _, c := range cases {
		if got := c.m.Kilometers(); !almostEqual(float64(got), float64(c.want)) {
			t.Errorf("(%v mi).Kilometers() = %v", c.m, got)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, km := range []Kilometers{1, 42.195, 1000} {
		got := km.Miles().Kilometers()
		if !almostEqual(float64(got), float64(km)) {
			t.Errorf("round trip %v km = %v", km, got)
		}
	}
}

func TestIsLongerThan(t *testing.T) {
	cases := []struct {
		km   Kilometers
		m    Miles
		want bool
	}{
		{2, 1, true},  // 2 км = 1.24 мили > 1 мили
		{1, 1, false}, // 1 км = 0.62 мили < 1 мили
		{0, 0, false},
		{10, 6, true}, // 10 км = 6.21 мили
		{10, 6.3, false},
	}
	for _, c := range cases {
		if got := c.km.IsLongerThan(c.m); got != c.want {
			t.Errorf("(%v km).IsLongerThan(%v mi) = %v", c.km, c.m, got)
		}
	}
}
