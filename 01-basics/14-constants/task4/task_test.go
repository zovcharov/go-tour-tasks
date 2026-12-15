package task4

import "testing"

func TestBytesToKB(t *testing.T) {
	cases := []struct{ b, want int }{
		{0, 0},
		{1023, 0},
		{1024, 1},
		{2048, 2},
		{1536, 1},
	}
	for _, c := range cases {
		if got := BytesToKB(c.b); got != c.want {
			t.Errorf("BytesToKB(%d) = %d, want %d", c.b, got, c.want)
		}
	}
}

func TestBytesToMB(t *testing.T) {
	cases := []struct{ b, want int }{
		{0, 0},
		{1048575, 0},
		{1048576, 1},
		{2097152, 2},
	}
	for _, c := range cases {
		if got := BytesToMB(c.b); got != c.want {
			t.Errorf("BytesToMB(%d) = %d, want %d", c.b, got, c.want)
		}
	}
}

func TestKBToBytes(t *testing.T) {
	cases := []struct{ kb, want int }{
		{0, 0},
		{1, 1024},
		{3, 3072},
	}
	for _, c := range cases {
		if got := KBToBytes(c.kb); got != c.want {
			t.Errorf("KBToBytes(%d) = %d, want %d", c.kb, got, c.want)
		}
	}
}

func TestMBToBytes(t *testing.T) {
	cases := []struct{ mb, want int }{
		{0, 0},
		{1, 1048576},
		{5, 5242880},
	}
	for _, c := range cases {
		if got := MBToBytes(c.mb); got != c.want {
			t.Errorf("MBToBytes(%d) = %d, want %d", c.mb, got, c.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, mb := range []int{1, 7, 100} {
		if got := BytesToMB(MBToBytes(mb)); got != mb {
			t.Errorf("BytesToMB(MBToBytes(%d)) = %d", mb, got)
		}
	}
}
