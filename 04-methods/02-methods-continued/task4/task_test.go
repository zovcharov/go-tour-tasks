package task4

import "testing"

func TestMinutesHours(t *testing.T) {
	cases := []struct {
		d       Duration
		minutes float64
		hours   float64
	}{
		{90, 1.5, 0.025},
		{3600, 60, 1},
		{0, 0, 0},
		{7200, 120, 2},
	}
	for _, c := range cases {
		if got := c.d.Minutes(); got != c.minutes {
			t.Errorf("(%d).Minutes() = %v, want %v", c.d, got, c.minutes)
		}
		if got := c.d.Hours(); got != c.hours {
			t.Errorf("(%d).Hours() = %v, want %v", c.d, got, c.hours)
		}
	}
}

func TestFormat(t *testing.T) {
	cases := []struct {
		d    Duration
		want string
	}{
		{0, "0s"},
		{45, "45s"},
		{60, "1m"},
		{90, "1m30s"},
		{3600, "1h"},
		{5400, "1h30m"},
		{3661, "1h1m"},
		{7200, "2h"},
		{-45, "-45s"},
		{-5400, "-1h30m"},
		{59, "59s"},
		{3599, "59m59s"},
	}
	for _, c := range cases {
		if got := c.d.Format(); got != c.want {
			t.Errorf("(%d).Format() = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestIsNegativeAbs(t *testing.T) {
	if !(Duration(-5)).IsNegative() {
		t.Error("(-5).IsNegative() = false")
	}
	if (Duration(5)).IsNegative() {
		t.Error("(5).IsNegative() = true")
	}
	if (Duration(0)).IsNegative() {
		t.Error("(0).IsNegative() = true")
	}
	if got := Duration(-100).Abs(); got != 100 {
		t.Errorf("(-100).Abs() = %d", got)
	}
	if got := Duration(100).Abs(); got != 100 {
		t.Errorf("(100).Abs() = %d", got)
	}
}
