package task5

import "testing"

func TestSeason(t *testing.T) {
	cases := []struct {
		month int
		want  string
	}{
		{1, "winter"},
		{2, "winter"},
		{3, "spring"},
		{5, "spring"},
		{6, "summer"},
		{8, "summer"},
		{9, "autumn"},
		{11, "autumn"},
		{12, "winter"},
		{0, "invalid"},
		{13, "invalid"},
		{-1, "invalid"},
	}
	for _, c := range cases {
		if got := Season(c.month); got != c.want {
			t.Errorf("Season(%d) = %q, want %q", c.month, got, c.want)
		}
	}
}
