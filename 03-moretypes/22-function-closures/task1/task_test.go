package task1

import "testing"

func TestCounter(t *testing.T) {
	c := Counter()
	for want := 1; want <= 5; want++ {
		if got := c(); got != want {
			t.Errorf("вызов %d: получили %d", want, got)
		}
	}
}

func TestCountersAreIndependent(t *testing.T) {
	c1 := Counter()
	c2 := Counter()
	c1()
	c1()
	c1()
	if got := c2(); got != 1 {
		t.Errorf("c2 после трёх вызовов c1: %d, want 1", got)
	}
	if got := c1(); got != 4 {
		t.Errorf("c1: %d, want 4", got)
	}
}

func TestCounterReturnedAnew(t *testing.T) {
	// каждый вызов Counter() — новый независимый счётчик
	a := Counter()()
	if a != 1 {
		t.Errorf("новый счётчик начал с %d", a)
	}
}
