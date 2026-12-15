package task5

import "testing"

func TestIsLeap(t *testing.T) {
	cases := []struct {
		year int
		want bool
	}{
		{2024, true},
		{2023, false},
		{1900, false},
		{2000, true},
	}
	for _, c := range cases {
		if got := IsLeap(c.year); got != c.want {
			t.Errorf("IsLeap(%d) = %v, want %v", c.year, got, c.want)
		}
	}
}

func TestDaysInMonth(t *testing.T) {
	cases := []struct {
		year, month int
		want        int
	}{
		{2023, 1, 31},
		{2023, 2, 28},
		{2024, 2, 29},
		{2023, 4, 30},
		{2023, 12, 31},
		{2023, 0, 0},
		{2023, 13, 0},
	}
	for _, c := range cases {
		if got := DaysInMonth(c.year, c.month); got != c.want {
			t.Errorf("DaysInMonth(%d, %d) = %d, want %d", c.year, c.month, got, c.want)
		}
	}
}

func TestIsValidDate(t *testing.T) {
	cases := []struct {
		d    Date
		want bool
	}{
		{Date{2023, 1, 31}, true},
		{Date{2023, 2, 28}, true},
		{Date{2023, 2, 29}, false},
		{Date{2024, 2, 29}, true},
		{Date{2023, 4, 31}, false},
		{Date{2023, 13, 1}, false},
		{Date{2023, 0, 15}, false},
		{Date{2023, 6, 0}, false},
		{Date{2023, 6, -1}, false},
	}
	for _, c := range cases {
		if got := IsValidDate(c.d); got != c.want {
			t.Errorf("IsValidDate(%v) = %v, want %v", c.d, got, c.want)
		}
	}
}
