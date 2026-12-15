package task3

import "testing"

func TestHitZone(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{-1, "miss"},
		{-100, "miss"},
		{0, "outer"},
		{49, "outer"},
		{50, "middle"},
		{79, "middle"},
		{80, "bullseye"},
		{100, "bullseye"},
		{101, "invalid"},
		{1000, "invalid"},
	}
	for _, c := range cases {
		if got := HitZone(c.score); got != c.want {
			t.Errorf("HitZone(%d) = %q, want %q", c.score, got, c.want)
		}
	}
}
