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
	}
	for _, c := range cases {
		if got := c.ip.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}

func TestParseIP(t *testing.T) {
	cases := []struct {
		s    string
		want IPAddr
		ok   bool
	}{
		{"127.0.0.1", IPAddr{127, 0, 0, 1}, true},
		{"192.168.1.1", IPAddr{192, 168, 1, 1}, true},
		{"0.0.0.0", IPAddr{0, 0, 0, 0}, true},
		{"255.255.255.255", IPAddr{255, 255, 255, 255}, true},
		{"256.1.1.1", IPAddr{}, false}, // октет > 255
		{"1.2.3", IPAddr{}, false},     // мало частей
		{"1.2.3.4.5", IPAddr{}, false}, // много частей
		{"a.b.c.d", IPAddr{}, false},   // не числа
		{"", IPAddr{}, false},
		{"1..2.3", IPAddr{}, false}, // пустая часть
	}
	for _, c := range cases {
		got, ok := ParseIP(c.s)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseIP(%q) = (%v, %v), want (%v, %v)", c.s, got, ok, c.want, c.ok)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, ip := range []IPAddr{{10, 0, 0, 1}, {172, 16, 5, 5}, {8, 8, 4, 4}} {
		parsed, ok := ParseIP(ip.String())
		if !ok || parsed != ip {
			t.Errorf("round trip %v: (%v, %v)", ip, parsed, ok)
		}
	}
}
