package task5

import "testing"

func TestInitials(t *testing.T) {
	cases := []struct{ in, want string }{
		{"ivan petrov", "I.P."},
		{"Anna Maria Smith", "A.M.S."},
		{"  петр   иванов ", "П.И."},
		{"", ""},
		{"   ", ""},
		{"madonna", "M."},
		{"ёж иждивенец", "Ё.И."},
		{"x y z", "X.Y.Z."},
	}
	for _, c := range cases {
		if got := Initials(c.in); got != c.want {
			t.Errorf("Initials(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
