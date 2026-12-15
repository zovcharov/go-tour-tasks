package task5

import "testing"

func TestNewWeek(t *testing.T) {
	want := [7]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	if got := NewWeek(); got != want {
		t.Errorf("NewWeek() = %v, want %v", got, want)
	}
}

func TestDayName(t *testing.T) {
	week := NewWeek()
	cases := []struct {
		day  int
		want string
	}{
		{1, "mon"},
		{5, "fri"},
		{7, "sun"},
		{0, ""},
		{8, ""},
		{-1, ""},
	}
	for _, c := range cases {
		if got := DayName(week, c.day); got != c.want {
			t.Errorf("DayName(%d) = %q, want %q", c.day, got, c.want)
		}
	}
}

func TestIsWeekend(t *testing.T) {
	cases := []struct {
		day  int
		want bool
	}{
		{6, true},
		{7, true},
		{5, false},
		{1, false},
		{0, false},
		{8, false},
	}
	for _, c := range cases {
		if got := IsWeekend(c.day); got != c.want {
			t.Errorf("IsWeekend(%d) = %v, want %v", c.day, got, c.want)
		}
	}
}
