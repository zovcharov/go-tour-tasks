package task1

import "testing"

func TestWeekday(t *testing.T) {
	cases := []struct {
		day  int
		want string
	}{
		{1, "понедельник"},
		{2, "вторник"},
		{3, "среда"},
		{4, "четверг"},
		{5, "пятница"},
		{6, "суббота"},
		{7, "воскресенье"},
		{0, "нет такого дня"},
		{8, "нет такого дня"},
		{-1, "нет такого дня"},
	}
	for _, c := range cases {
		if got := Weekday(c.day); got != c.want {
			t.Errorf("Weekday(%d) = %q, want %q", c.day, got, c.want)
		}
	}
}
