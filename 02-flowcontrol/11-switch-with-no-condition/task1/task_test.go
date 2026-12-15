package task1

import "testing"

func TestTimeOfDay(t *testing.T) {
	cases := []struct {
		hour int
		want string
	}{
		{0, "night"},
		{5, "night"},
		{6, "morning"},
		{11, "morning"},
		{12, "day"},
		{17, "day"},
		{18, "evening"},
		{23, "evening"},
		{-1, "invalid"},
		{24, "invalid"},
		{100, "invalid"},
	}
	for _, c := range cases {
		if got := TimeOfDay(c.hour); got != c.want {
			t.Errorf("TimeOfDay(%d) = %q, want %q", c.hour, got, c.want)
		}
	}
}
