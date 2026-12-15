package task1

import "testing"

func TestGreet(t *testing.T) {
	cases := []struct{ name, want string }{
		{"Bob", "Hello, Bob!"},
		{"Анна", "Hello, Анна!"},
		{"", "Hello, !"},
	}
	for _, c := range cases {
		if got := Greet(c.name); got != c.want {
			t.Errorf("Greet(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
