package task4

import "testing"

func TestFormatUser(t *testing.T) {
	cases := []struct {
		name string
		age  int
		want string
	}{
		{"Alice", 30, "Alice (30)"},
		{"Bob", 0, "Bob (0)"},
		{"", -5, " (-5)"},
		{"Анна", 25, "Анна (25)"},
		{"x", 1000000, "x (1000000)"},
	}
	for _, c := range cases {
		if got := FormatUser(c.name, c.age); got != c.want {
			t.Errorf("FormatUser(%q, %d) = %q, want %q", c.name, c.age, got, c.want)
		}
	}
}
