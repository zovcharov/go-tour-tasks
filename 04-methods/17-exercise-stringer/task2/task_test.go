package task2

import "testing"

func TestString(t *testing.T) {
	cases := []struct {
		m    MACAddr
		want string
	}{
		{MACAddr{0x01, 0x23, 0x45, 0x67, 0x89, 0xab}, "01:23:45:67:89:ab"},
		{MACAddr{0, 0, 0, 0, 0, 0}, "00:00:00:00:00:00"},
		{MACAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, "ff:ff:ff:ff:ff:ff"},
		{MACAddr{0x0a, 0x1b, 0x2c, 0x3d, 0x4e, 0x5f}, "0a:1b:2c:3d:4e:5f"},
	}
	for _, c := range cases {
		if got := c.m.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}

func TestIsZero(t *testing.T) {
	if !(MACAddr{}).IsZero() {
		t.Error("IsZero(нулевой) = false")
	}
	if (MACAddr{1}).IsZero() {
		t.Error("IsZero(ненулевой) = true")
	}
}

func TestIsMulticast(t *testing.T) {
	cases := []struct {
		m    MACAddr
		want bool
	}{
		{MACAddr{0x01, 0, 0, 0, 0, 0}, true},
		{MACAddr{0x02, 0, 0, 0, 0, 0}, false},
		{MACAddr{0xff, 0, 0, 0, 0, 0}, true},
		{MACAddr{0, 0, 0, 0, 0, 0}, false},
	}
	for _, c := range cases {
		if got := c.m.IsMulticast(); got != c.want {
			t.Errorf("%v.IsMulticast() = %v", c.m, got)
		}
	}
}
