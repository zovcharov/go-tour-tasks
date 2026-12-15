package task3

import "testing"

func TestProcess(t *testing.T) {
	cases := []struct{ name, want string }{
		{"Bob", "[start]Bob[end]"},
		{"", "[start][end]"},
		{"Анна", "[start]Анна[end]"},
	}
	for _, c := range cases {
		if got := Process(c.name); got != c.want {
			t.Errorf("Process(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
