package task1

import "testing"

func TestAbs(t *testing.T) {
	v := Vertex{3, 4}
	if got := v.Abs(); got != 5 {
		t.Errorf("Abs = %v", got)
	}
}

func TestUseValueAndPointer(t *testing.T) {
	v := Vertex{3, 4}
	if got := UseValue(v); got != 5 {
		t.Errorf("UseValue = %v", got)
	}
	if got := UsePointer(&v); got != 5 {
		t.Errorf("UsePointer = %v", got)
	}
	// через указатель метод со значением ресивера вызывается напрямую
	p := &Vertex{6, 8}
	if got := p.Abs(); got != 10 {
		t.Errorf("p.Abs() через указатель = %v", got)
	}
}

func TestSumBoth(t *testing.T) {
	v := Vertex{3, 4}
	p := &Vertex{6, 8}
	if got := SumBoth(v, p); got != 15 {
		t.Errorf("SumBoth = %v, want 15", got)
	}
}
