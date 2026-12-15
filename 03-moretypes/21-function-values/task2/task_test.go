package task2

import "testing"

func TestAdder(t *testing.T) {
	add5 := Adder(5)
	if got := add5(3); got != 8 {
		t.Errorf("add5(3) = %d", got)
	}
	if got := add5(-5); got != 0 {
		t.Errorf("add5(-5) = %d", got)
	}
	addNeg := Adder(-10)
	if got := addNeg(10); got != 0 {
		t.Errorf("Adder(-10)(10) = %d", got)
	}
}

func TestMultiplier(t *testing.T) {
	times3 := Multiplier(3)
	if got := times3(4); got != 12 {
		t.Errorf("times3(4) = %d", got)
	}
	zero := Multiplier(0)
	if got := zero(100); got != 0 {
		t.Errorf("Multiplier(0)(100) = %d", got)
	}
}

func TestOperation(t *testing.T) {
	cases := []struct {
		op   string
		a, b int
		want int
	}{
		{"+", 2, 3, 5},
		{"-", 2, 3, -1},
		{"*", 2, 3, 6},
	}
	for _, c := range cases {
		f := Operation(c.op)
		if f == nil {
			t.Fatalf("Operation(%q) = nil", c.op)
		}
		if got := f(c.a, c.b); got != c.want {
			t.Errorf("Operation(%q)(%d, %d) = %d, want %d", c.op, c.a, c.b, got, c.want)
		}
	}
	if f := Operation("/"); f != nil {
		t.Error("Operation(/) должна вернуть nil")
	}
	if f := Operation(""); f != nil {
		t.Error("Operation(\"\") должна вернуть nil")
	}
}
