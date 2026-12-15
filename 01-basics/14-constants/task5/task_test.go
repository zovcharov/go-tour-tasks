package task5

import "testing"

func TestSecondsConstants(t *testing.T) {
	if got := SecondsInMinute(); got != 60 {
		t.Errorf("SecondsInMinute() = %d, want 60", got)
	}
	if got := SecondsInHour(); got != 3600 {
		t.Errorf("SecondsInHour() = %d, want 3600", got)
	}
	if got := SecondsInDay(); got != 86400 {
		t.Errorf("SecondsInDay() = %d, want 86400", got)
	}
	if got := SecondsInYear(); got != 31536000 {
		t.Errorf("SecondsInYear() = %d, want 31536000", got)
	}
}

func TestSecondsIn(t *testing.T) {
	cases := []struct {
		weeks, days, hours int
		want               int
	}{
		{0, 0, 0, 0},
		{0, 0, 1, 3600},
		{0, 1, 0, 86400},
		{1, 0, 0, 604800},
		{1, 1, 1, 604800 + 86400 + 3600},
		{2, 3, 4, 2*604800 + 3*86400 + 4*3600},
	}
	for _, c := range cases {
		if got := SecondsIn(c.weeks, c.days, c.hours); got != c.want {
			t.Errorf("SecondsIn(%d, %d, %d) = %d, want %d",
				c.weeks, c.days, c.hours, got, c.want)
		}
	}
}
