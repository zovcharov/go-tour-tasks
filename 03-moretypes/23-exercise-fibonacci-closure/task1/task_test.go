package task1

import "testing"

func TestFibonacci(t *testing.T) {
	f := Fibonacci()
	want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89, 144}
	for i, w := range want {
		if got := f(); got != w {
			t.Errorf("f() #%d = %d, want %d", i, got, w)
		}
	}
}

func TestFibonacciIndependent(t *testing.T) {
	a := Fibonacci()
	b := Fibonacci()
	a()
	a()
	a()
	if got := b(); got != 0 {
		t.Errorf("независимый генератор начал с %d, want 0", got)
	}
}

func TestFibonacciProperty(t *testing.T) {
	// каждое число — сумма двух предыдущих
	f := Fibonacci()
	x, y := f(), f()
	for i := 0; i < 20; i++ {
		z := f()
		if z != x+y {
			t.Errorf("нарушено свойство Фибоначчи: %d + %d != %d", x, y, z)
		}
		x, y = y, z
	}
}
