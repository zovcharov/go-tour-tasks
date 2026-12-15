package task1

import (
	"math"
	"testing"
)

func TestSqrt(t *testing.T) {
	got, err := Sqrt(4)
	if err != nil || got != 2 {
		t.Errorf("Sqrt(4) = (%v, %v)", got, err)
	}
	got, err = Sqrt(2)
	if err != nil || math.Abs(got-math.Sqrt2) > 1e-9 {
		t.Errorf("Sqrt(2) = (%v, %v)", got, err)
	}
	got, err = Sqrt(0)
	if err != nil || got != 0 {
		t.Errorf("Sqrt(0) = (%v, %v)", got, err)
	}
	_, err = Sqrt(-4)
	if err == nil {
		t.Fatal("Sqrt(-4) не вернул ошибку")
	}
	if err.Error() != "cannot Sqrt negative number: -4" {
		t.Errorf("текст ошибки = %q", err.Error())
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 3)
	if err != nil || got != 3 {
		t.Errorf("Divide(10, 3) = (%v, %v)", got, err)
	}
	_, err = Divide(1, 0)
	if err == nil || err.Error() != "division by zero" {
		t.Errorf("Divide(1, 0) err = %v", err)
	}
}

func TestParsePort(t *testing.T) {
	cases := []struct {
		s    string
		want int
		ok   bool
	}{
		{"80", 80, true},
		{"65535", 65535, true},
		{"1", 1, true},
		{"0", 0, false},
		{"65536", 0, false},
		{"-1", 0, false},
		{"abc", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, err := ParsePort(c.s)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("ParsePort(%q) = (%d, %v)", c.s, got, err)
		}
		if !c.ok && err == nil {
			t.Errorf("ParsePort(%q) не вернул ошибку", c.s)
		}
	}
}
