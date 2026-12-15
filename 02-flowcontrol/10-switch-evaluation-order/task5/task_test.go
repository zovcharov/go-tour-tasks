package task5

import "testing"

func TestStatusKind(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{100, "1xx"},
		{199, "1xx"},
		{200, "2xx"},
		{204, "2xx"},
		{299, "2xx"},
		{301, "3xx"},
		{400, "4xx"},
		{404, "4xx"},
		{500, "5xx"},
		{599, "5xx"},
		{99, "???"},
		{600, "???"},
		{0, "???"},
		{-200, "???"},
	}
	for _, c := range cases {
		if got := StatusKind(c.code); got != c.want {
			t.Errorf("StatusKind(%d) = %q, want %q", c.code, got, c.want)
		}
	}
}
