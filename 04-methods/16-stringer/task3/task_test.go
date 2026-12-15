package task3

import (
	"fmt"
	"testing"
)

func TestCounterString(t *testing.T) {
	c := &Counter{N: 5}
	if got := c.String(); got != "Counter(5)" {
		t.Errorf("String = %q", got)
	}
	if got := fmt.Sprintf("%v", c); got != "Counter(5)" {
		t.Errorf("Sprintf = %q", got)
	}
	c.Inc()
	if got := fmt.Sprintf("%v", c); got != "Counter(6)" {
		t.Errorf("после Inc: %q", got)
	}
	var nilCounter *Counter
	if got := nilCounter.String(); got != "Counter(nil)" {
		t.Errorf("nil.String() = %q", got)
	}
	if got := fmt.Sprintf("%v", nilCounter); got != "Counter(nil)" {
		t.Errorf("Sprintf(nil) = %q", got)
	}
}

func TestTempString(t *testing.T) {
	cases := []struct {
		temp Temp
		want string
	}{
		{36.6, "36.6°C"},
		{0, "0°C"},
		{-10.5, "-10.5°C"},
		{100, "100°C"},
	}
	for _, c := range cases {
		if got := c.temp.String(); got != c.want {
			t.Errorf("(%v).String() = %q, want %q", c.temp, got, c.want)
		}
	}
	// работает и для указателя (значение ресивера)
	p := Temp(21.5)
	if got := fmt.Sprintf("%v", &p); got != "21.5°C" {
		t.Errorf("Sprintf(&p) = %q", got)
	}
}
