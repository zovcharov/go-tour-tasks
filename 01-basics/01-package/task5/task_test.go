package task5_test

import (
	"testing"

	"gotour/01-basics/01-package/task5"
)

func TestFullName(t *testing.T) {
	cases := []struct {
		first, last, want string
	}{
		{"Ivan", "Petrov", "Ivan Petrov"},
		{"", "Petrov", "Petrov"},
		{"Ivan", "", "Ivan"},
		{"", "", ""},
		{"Анна", "Сидорова", "Анна Сидорова"},
		{" ", "", " "},
	}
	for _, c := range cases {
		if got := task5.FullName(c.first, c.last); got != c.want {
			t.Errorf("FullName(%q, %q) = %q, want %q", c.first, c.last, got, c.want)
		}
	}
}
