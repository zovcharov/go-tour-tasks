package task5

import (
	"strconv"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	cases := []struct {
		i    int
		want string
	}{
		{0, "FizzBuzz"},
		{1, "1"},
		{3, "Fizz"},
		{5, "Buzz"},
		{7, "7"},
		{9, "Fizz"},
		{10, "Buzz"},
		{15, "FizzBuzz"},
		{30, "FizzBuzz"},
		{-3, "Fizz"},
		{-5, "Buzz"},
		{-15, "FizzBuzz"},
		{-7, "-7"},
	}
	for _, c := range cases {
		if got := FizzBuzz(c.i); got != c.want {
			t.Errorf("FizzBuzz(%d) = %q, want %q", c.i, got, c.want)
		}
	}
}

func TestFizzBuzzRange(t *testing.T) {
	// проверка непротиворечивости на диапазоне 1..100
	for i := 1; i <= 100; i++ {
		got := FizzBuzz(i)
		switch {
		case i%15 == 0 && got != "FizzBuzz":
			t.Errorf("FizzBuzz(%d) = %q", i, got)
		case i%15 != 0 && i%3 == 0 && got != "Fizz":
			t.Errorf("FizzBuzz(%d) = %q", i, got)
		case i%15 != 0 && i%5 == 0 && got != "Buzz":
			t.Errorf("FizzBuzz(%d) = %q", i, got)
		case i%3 != 0 && i%5 != 0 && got != strconv.Itoa(i):
			t.Errorf("FizzBuzz(%d) = %q, want %d", i, got, i)
		}
	}
}
