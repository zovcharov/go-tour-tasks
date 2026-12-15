package task4

import "testing"

func TestTribonacci(t *testing.T) {
	f := Tribonacci()
	want := []int{0, 1, 1, 2, 4, 7, 13, 24, 44, 81}
	for i, w := range want {
		if got := f(); got != w {
			t.Errorf("Tribonacci #%d = %d, want %d", i, got, w)
		}
	}
}

func TestTribonacciProperty(t *testing.T) {
	f := Tribonacci()
	a, b, c := f(), f(), f()
	for i := 0; i < 15; i++ {
		d := f()
		if d != a+b+c {
			t.Errorf("%d + %d + %d != %d", a, b, c, d)
		}
		a, b, c = b, c, d
	}
}

func TestLucas(t *testing.T) {
	f := Lucas()
	want := []int{2, 1, 3, 4, 7, 11, 18, 29}
	for i, w := range want {
		if got := f(); got != w {
			t.Errorf("Lucas #%d = %d, want %d", i, got, w)
		}
	}
}
