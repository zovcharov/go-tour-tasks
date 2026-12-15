package task5

import "testing"

func TestIncBad(t *testing.T) {
	c := Counter{N: 5}
	got := c.IncBad()
	if got.N != 6 {
		t.Errorf("IncBad вернул %d, want 6", got.N)
	}
	if c.N != 5 {
		t.Errorf("IncBad изменил оригинал: %d", c.N)
	}
}

func TestIncGood(t *testing.T) {
	c := Counter{N: 5}
	c.IncGood()
	c.IncGood()
	if c.N != 7 {
		t.Errorf("после двух IncGood: %d, want 7", c.N)
	}
}

func TestDoubleIt(t *testing.T) {
	c := Counter{N: 21}
	DoubleIt(&c)
	if c.N != 42 {
		t.Errorf("после DoubleIt: %d, want 42", c.N)
	}
	DoubleIt(nil) // без паники
}
