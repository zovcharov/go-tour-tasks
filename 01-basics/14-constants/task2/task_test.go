package task2

import "testing"

func TestIsSuccess(t *testing.T) {
	cases := []struct {
		code int
		want bool
	}{
		{200, true},
		{201, true},
		{299, true},
		{199, false},
		{300, false},
		{404, false},
		{0, false},
	}
	for _, c := range cases {
		if got := IsSuccess(c.code); got != c.want {
			t.Errorf("IsSuccess(%d) = %v, want %v", c.code, got, c.want)
		}
	}
}

func TestIsClientError(t *testing.T) {
	cases := []struct {
		code int
		want bool
	}{
		{400, true},
		{404, true},
		{499, true},
		{399, false},
		{500, false},
	}
	for _, c := range cases {
		if got := IsClientError(c.code); got != c.want {
			t.Errorf("IsClientError(%d) = %v, want %v", c.code, got, c.want)
		}
	}
}

func TestStatusCategory(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{100, "informational"},
		{101, "informational"},
		{200, "success"},
		{204, "success"},
		{301, "redirect"},
		{404, "client error"},
		{500, "server error"},
		{503, "server error"},
		{99, "unknown"},
		{600, "unknown"},
		{0, "unknown"},
	}
	for _, c := range cases {
		if got := StatusCategory(c.code); got != c.want {
			t.Errorf("StatusCategory(%d) = %q, want %q", c.code, got, c.want)
		}
	}
}
