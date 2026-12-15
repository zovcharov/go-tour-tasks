package task2_test

import (
	"testing"

	"gotour/01-basics/01-package/task2"
)

func TestGreet(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Аня", "Привет, Аня!"},
		{"Bob", "Привет, Bob!"},
		{"", "Привет, мир!"},
		{" ", "Привет,  !"},
		{"Анна-Мария", "Привет, Анна-Мария!"},
	}
	for _, c := range cases {
		if got := task2.Greet(c.name); got != c.want {
			t.Errorf("Greet(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
