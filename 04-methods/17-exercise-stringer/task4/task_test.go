package task4

import "testing"

func TestString(t *testing.T) {
	cases := []struct {
		d    Date
		want string
	}{
		{Date{2024, 1, 15}, "2024-01-15"},
		{Date{2023, 12, 31}, "2023-12-31"},
		{Date{999, 1, 1}, "0999-01-01"},
		{Date{2024, 11, 5}, "2024-11-05"},
	}
	for _, c := range cases {
		if got := c.d.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}

func TestIsValid(t *testing.T) {
	cases := []struct {
		d    Date
		want bool
	}{
		{Date{2024, 2, 29}, true},
		{Date{2023, 2, 29}, false},
		{Date{2023, 4, 31}, false},
		{Date{2023, 4, 30}, true},
		{Date{2023, 13, 1}, false},
		{Date{2023, 0, 10}, false},
		{Date{2023, 6, 0}, false},
	}
	for _, c := range cases {
		if got := c.d.IsValid(); got != c.want {
			t.Errorf("%v.IsValid() = %v", c.d, got)
		}
	}
}

func TestDaysInMonth(t *testing.T) {
	cases := []struct {
		d    Date
		want int
	}{
		{Date{2024, 2, 1}, 29},
		{Date{2023, 2, 1}, 28},
		{Date{2023, 1, 1}, 31},
		{Date{2023, 4, 1}, 30},
	}
	for _, c := range cases {
		if got := c.d.DaysInMonth(); got != c.want {
			t.Errorf("%v.DaysInMonth() = %d", c.d, got)
		}
	}
}

func TestAddDays(t *testing.T) {
	cases := []struct {
		d    Date
		n    int
		want Date
	}{
		{Date{2023, 1, 15}, 5, Date{2023, 1, 20}},
		{Date{2023, 1, 30}, 10, Date{2023, 1, 31}},  // зажато сверху
		{Date{2023, 1, 5}, -10, Date{2023, 1, 1}},   // зажато снизу
		{Date{2024, 2, 27}, 5, Date{2024, 2, 29}},   // високосный февраль
		{Date{2023, 1, 15}, 0, Date{2023, 1, 15}},
	}
	for _, c := range cases {
		if got := c.d.AddDays(c.n); got != c.want {
			t.Errorf("%v.AddDays(%d) = %v, want %v", c.d, c.n, got, c.want)
		}
	}
}
