package task2

import "testing"

func TestAgeGroup(t *testing.T) {
	cases := []struct {
		age  int
		want string
	}{
		{-1, "invalid"},
		{0, "child"},
		{11, "child"},
		{12, "teen"},
		{17, "teen"},
		{18, "adult"},
		{64, "adult"},
		{65, "senior"},
		{100, "senior"},
	}
	for _, c := range cases {
		if got := AgeGroup(c.age); got != c.want {
			t.Errorf("AgeGroup(%d) = %q, want %q", c.age, got, c.want)
		}
	}
}
