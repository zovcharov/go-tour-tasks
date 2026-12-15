package task3

import "testing"

func TestGrade(t *testing.T) {
	cases := []struct {
		s    Score
		want string
	}{
		{100, "A"},
		{90, "A"},
		{89, "B"},
		{75, "C"},
		{60, "D"},
		{59, "F"},
		{0, "F"},
		{101, "?"},
		{-5, "?"},
	}
	for _, c := range cases {
		if got := c.s.Grade(); got != c.want {
			t.Errorf("(%d).Grade() = %q, want %q", c.s, got, c.want)
		}
	}
}

func TestIsPassing(t *testing.T) {
	cases := []struct {
		s    Score
		want bool
	}{
		{59, false},
		{60, true},
		{100, true},
		{0, false},
	}
	for _, c := range cases {
		if got := c.s.IsPassing(); got != c.want {
			t.Errorf("(%d).IsPassing() = %v", c.s, got)
		}
	}
}

func TestPercent(t *testing.T) {
	cases := []struct {
		s    Score
		want float64
	}{
		{50, 0.5},
		{100, 1},
		{0, 0},
		{75, 0.75},
	}
	for _, c := range cases {
		if got := c.s.Percent(); got != c.want {
			t.Errorf("(%d).Percent() = %v", c.s, got)
		}
	}
}

func TestClamp(t *testing.T) {
	cases := []struct {
		s    Score
		want Score
	}{
		{50, 50},
		{-10, 0},
		{150, 100},
		{0, 0},
		{100, 100},
	}
	for _, c := range cases {
		if got := c.s.Clamp(); got != c.want {
			t.Errorf("(%d).Clamp() = %d", c.s, got)
		}
	}
}
