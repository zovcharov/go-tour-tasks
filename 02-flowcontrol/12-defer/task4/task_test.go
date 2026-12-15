package task4

import "testing"

func TestUseResource(t *testing.T) {
	cases := []struct{ name, want string }{
		{"db", "open(db);work;close(db);"},
		{"file", "open(file);work;close(file);"},
		{"", "open();work;close();"},
	}
	for _, c := range cases {
		if got := UseResource(c.name); got != c.want {
			t.Errorf("UseResource(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
