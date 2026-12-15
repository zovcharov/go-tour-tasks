package task1

import "testing"

func TestString(t *testing.T) {
	cases := []struct {
		ip   IPAddr
		want string
	}{
		{IPAddr{127, 0, 0, 1}, "127.0.0.1"},
		{IPAddr{192, 168, 1, 1}, "192.168.1.1"},
		{IPAddr{0, 0, 0, 0}, "0.0.0.0"},
		{IPAddr{255, 255, 255, 255}, "255.255.255.255"},
		{IPAddr{8, 8, 8, 8}, "8.8.8.8"},
	}
	for _, c := range cases {
		if got := c.ip.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}

func TestIsLoopback(t *testing.T) {
	cases := []struct {
		ip   IPAddr
		want bool
	}{
		{IPAddr{127, 0, 0, 1}, true},
		{IPAddr{127, 1, 2, 3}, true},
		{IPAddr{192, 168, 1, 1}, false},
		{IPAddr{0, 0, 0, 0}, false},
	}
	for _, c := range cases {
		if got := c.ip.IsLoopback(); got != c.want {
			t.Errorf("%v.IsLoopback() = %v", c.ip, got)
		}
	}
}

func TestIsZero(t *testing.T) {
	if !(IPAddr{0, 0, 0, 0}).IsZero() {
		t.Error("IsZero(0.0.0.0) = false")
	}
	if (IPAddr{127, 0, 0, 1}).IsZero() {
		t.Error("IsZero(127.0.0.1) = true")
	}
}
