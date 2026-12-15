package task1

import "testing"

func TestClassify(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{-100, "negative"},
		{-1, "negative"},
		{0, "zero"},
		{1, "small"},
		{9, "small"},
		{10, "medium"},
		{99, "medium"},
		{100, "big"},
		{1000000, "big"},
	}
	for _, c := range cases {
		if got := Classify(c.n); got != c.want {
			t.Errorf("Classify(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
