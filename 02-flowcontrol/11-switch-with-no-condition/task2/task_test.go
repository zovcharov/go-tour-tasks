package task2

import "testing"

func TestWaterState(t *testing.T) {
	cases := []struct {
		celsius float64
		want    string
	}{
		{-10, "ice"},
		{0, "ice"},
		{0.1, "liquid"},
		{50, "liquid"},
		{99.9, "liquid"},
		{100, "steam"},
		{150, "steam"},
	}
	for _, c := range cases {
		if got := WaterState(c.celsius); got != c.want {
			t.Errorf("WaterState(%v) = %q, want %q", c.celsius, got, c.want)
		}
	}
}
