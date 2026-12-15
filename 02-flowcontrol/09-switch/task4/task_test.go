package task4

import "testing"

func TestHumanSize(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{2048, "2 KB"},
		{1048575, "1023 KB"},
		{1048576, "1 MB"},
		{1073741824, "1 GB"},
		{5368709120, "5 GB"},
		{-5, "0 B"},
	}
	for _, c := range cases {
		if got := HumanSize(c.bytes); got != c.want {
			t.Errorf("HumanSize(%d) = %q, want %q", c.bytes, got, c.want)
		}
	}
}
