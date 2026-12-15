package task5

import "testing"

func TestMethodAllowed(t *testing.T) {
	cases := []struct {
		method string
		want   bool
	}{
		{"GET", true},
		{"POST", true},
		{"PUT", true},
		{"PATCH", true},
		{"DELETE", true},
		{"HEAD", false},
		{"OPTIONS", false},
		{"get", false},
		{"", false},
	}
	for _, c := range cases {
		if got := MethodAllowed(c.method); got != c.want {
			t.Errorf("MethodAllowed(%q) = %v, want %v", c.method, got, c.want)
		}
	}
}

func TestMethodIsWrite(t *testing.T) {
	cases := []struct {
		method string
		want   bool
	}{
		{"GET", false},
		{"POST", true},
		{"PUT", true},
		{"PATCH", true},
		{"DELETE", true},
		{"HEAD", false},
		{"", false},
	}
	for _, c := range cases {
		if got := MethodIsWrite(c.method); got != c.want {
			t.Errorf("MethodIsWrite(%q) = %v, want %v", c.method, got, c.want)
		}
	}
}
