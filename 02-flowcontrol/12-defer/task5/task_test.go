package task5

import "testing"

func TestValidateAndDouble(t *testing.T) {
	cases := []struct {
		x      int
		result int
		err    string
	}{
		{5, 10, ""},
		{0, 0, ""},
		{100, 200, ""},
		{-3, 0, "negative"},
		{-1, 0, "negative"},
	}
	for _, c := range cases {
		result, err := ValidateAndDouble(c.x)
		if result != c.result || err != c.err {
			t.Errorf("ValidateAndDouble(%d) = (%d, %q), want (%d, %q)",
				c.x, result, err, c.result, c.err)
		}
	}
}
