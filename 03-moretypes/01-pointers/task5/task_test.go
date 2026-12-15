package task5

import "testing"

func TestNewInt(t *testing.T) {
	p := NewInt(42)
	if p == nil {
		t.Fatal("NewInt(42) вернул nil")
	}
	if *p != 42 {
		t.Errorf("*NewInt(42) = %d, want 42", *p)
	}
}

func TestNewIntIndependent(t *testing.T) {
	x := 10
	p := NewInt(x)
	*p = 99
	if x != 10 {
		t.Errorf("изменение *p затронуло исходную переменную: x = %d", x)
	}
}

func TestClone(t *testing.T) {
	x := 5
	c := Clone(&x)
	if c == nil || *c != 5 {
		t.Fatalf("Clone(&5) = %v", c)
	}
	*c = 100
	if x != 5 {
		t.Errorf("Clone не независим: x = %d", x)
	}
}

func TestCloneNil(t *testing.T) {
	if got := Clone(nil); got != nil {
		t.Errorf("Clone(nil) = %v, want nil", got)
	}
}
