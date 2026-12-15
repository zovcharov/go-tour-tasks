package task3

import "testing"

func TestPasswordStrength(t *testing.T) {
	cases := []struct {
		length int
		want   string
	}{
		{-1, "invalid"},
		{0, "invalid"},
		{1, "weak"},
		{5, "weak"},
		{6, "medium"},
		{9, "medium"},
		{10, "strong"},
		{15, "strong"},
		{16, "very strong"},
		{100, "very strong"},
	}
	for _, c := range cases {
		if got := PasswordStrength(c.length); got != c.want {
			t.Errorf("PasswordStrength(%d) = %q, want %q", c.length, got, c.want)
		}
	}
}
