package task1

import "testing"

func TestIncrement(t *testing.T) {
	c := Counter{0}
	Increment(&c)
	if c.Value != 1 {
		t.Errorf("после Increment: %d, want 1", c.Value)
	}
	Increment(&c)
	Increment(&c)
	if c.Value != 3 {
		t.Errorf("после трёх Increment: %d, want 3", c.Value)
	}
}

func TestAdd(t *testing.T) {
	c := Counter{10}
	Add(&c, 5)
	if c.Value != 15 {
		t.Errorf("после Add(5): %d, want 15", c.Value)
	}
	Add(&c, -20)
	if c.Value != -5 {
		t.Errorf("после Add(-20): %d, want -5", c.Value)
	}
}

func TestGet(t *testing.T) {
	c := Counter{42}
	if got := Get(&c); got != 42 {
		t.Errorf("Get = %d, want 42", got)
	}
	if got := Get(nil); got != 0 {
		t.Errorf("Get(nil) = %d, want 0", got)
	}
}

func TestNilSafety(t *testing.T) {
	Increment(nil)
	Add(nil, 5)
}
