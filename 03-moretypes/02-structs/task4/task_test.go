package task4

import "testing"

func TestIsValid(t *testing.T) {
	cases := []struct {
		t    Time
		want bool
	}{
		{Time{0, 0}, true},
		{Time{23, 59}, true},
		{Time{9, 5}, true},
		{Time{24, 0}, false},
		{Time{12, 60}, false},
		{Time{-1, 30}, false},
		{Time{10, -5}, false},
	}
	for _, c := range cases {
		if got := IsValid(c.t); got != c.want {
			t.Errorf("IsValid(%v) = %v, want %v", c.t, got, c.want)
		}
	}
}

func TestToMinutes(t *testing.T) {
	cases := []struct {
		t    Time
		want int
	}{
		{Time{0, 0}, 0},
		{Time{1, 30}, 90},
		{Time{23, 59}, 1439},
		{Time{25, 0}, -1},
	}
	for _, c := range cases {
		if got := ToMinutes(c.t); got != c.want {
			t.Errorf("ToMinutes(%v) = %d, want %d", c.t, got, c.want)
		}
	}
}

func TestToString(t *testing.T) {
	cases := []struct {
		t    Time
		want string
	}{
		{Time{9, 5}, "09:05"},
		{Time{0, 0}, "00:00"},
		{Time{23, 59}, "23:59"},
		{Time{12, 30}, "12:30"},
		{Time{25, 0}, "invalid"},
	}
	for _, c := range cases {
		if got := ToString(c.t); got != c.want {
			t.Errorf("ToString(%v) = %q, want %q", c.t, got, c.want)
		}
	}
}
