package task4

import "testing"

func TestOnce(t *testing.T) {
	calls := 0
	f := Once(func() { calls++ })
	f()
	f()
	f()
	if calls != 1 {
		t.Errorf("f вызвана %d раз, want 1", calls)
	}
}

func TestOnceIndependent(t *testing.T) {
	calls := 0
	f1 := Once(func() { calls++ })
	f2 := Once(func() { calls++ })
	f1()
	f1()
	f2()
	if calls != 2 {
		t.Errorf("независимые Once: %d, want 2", calls)
	}
}

func TestMemoize(t *testing.T) {
	calls := 0
	expensive := func(x int) int {
		calls++
		return x * x
	}
	memo := Memoize(expensive)

	if got := memo(5); got != 25 {
		t.Errorf("memo(5) = %d", got)
	}
	if got := memo(5); got != 25 {
		t.Errorf("memo(5) повтор = %d", got)
	}
	if calls != 1 {
		t.Errorf("f вызвана %d раз, want 1", calls)
	}
	if got := memo(3); got != 9 {
		t.Errorf("memo(3) = %d", got)
	}
	if calls != 2 {
		t.Errorf("f вызвана %d раз, want 2", calls)
	}
	if got := memo(5); got != 25 || calls != 2 {
		t.Errorf("кэш сломан: got=%d calls=%d", got, calls)
	}
}

func TestMemoizeNegative(t *testing.T) {
	memo := Memoize(func(x int) int { return x * 10 })
	if got := memo(-3); got != -30 {
		t.Errorf("memo(-3) = %d", got)
	}
	if got := memo(-3); got != -30 {
		t.Errorf("memo(-3) повтор = %d", got)
	}
}
