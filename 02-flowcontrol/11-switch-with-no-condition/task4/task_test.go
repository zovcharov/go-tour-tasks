package task4

import "testing"

func TestDiskStatus(t *testing.T) {
	cases := []struct {
		used float64
		want string
	}{
		{-1, "invalid"},
		{0, "ok"},
		{50, "ok"},
		{69.9, "ok"},
		{70, "warning"},
		{89.9, "warning"},
		{90, "critical"},
		{100, "critical"},
		{100.1, "invalid"},
		{150, "invalid"},
	}
	for _, c := range cases {
		if got := DiskStatus(c.used); got != c.want {
			t.Errorf("DiskStatus(%v) = %q, want %q", c.used, got, c.want)
		}
	}
}
