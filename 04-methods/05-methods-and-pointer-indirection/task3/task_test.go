package task3

import "testing"

func TestSumForms(t *testing.T) {
	p := &Point{3, 4}
	if got := SumExplicit(p); got != 7 {
		t.Errorf("SumExplicit = %d", got)
	}
	if got := SumShort(p); got != 7 {
		t.Errorf("SumShort = %d", got)
	}
	if SumExplicit(p) != SumShort(p) {
		t.Error("формы вызова расходятся")
	}
}

func TestMoveForms(t *testing.T) {
	p := &Point{0, 0}
	p.Move(1, 2)
	if *p != (Point{1, 2}) {
		t.Errorf("после p.Move: %v", p)
	}
	MoveExplicit(p, 3, 4)
	if *p != (Point{4, 6}) {
		t.Errorf("после MoveExplicit: %v", p)
	}
}
