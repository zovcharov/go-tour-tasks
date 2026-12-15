package task2

import "testing"

func TestCallOnValue(t *testing.T) {
	if got := CallOnValue(); got != 1 {
		t.Errorf("CallOnValue = %d, want 1", got)
	}
}

func TestCallOnPointer(t *testing.T) {
	if got := CallOnPointer(); got != 1 {
		t.Errorf("CallOnPointer = %d, want 1", got)
	}
}

func TestCallOnField(t *testing.T) {
	if got := CallOnField(); got != 1 {
		t.Errorf("CallOnField = %d, want 1", got)
	}
}

func TestIncDirect(t *testing.T) {
	// все три способа эквивалентны
	c := Counter{}
	c.Inc() // == (&c).Inc()
	if c.N != 1 {
		t.Errorf("c.Inc() на адресуемом: %d", c.N)
	}
	p := &Counter{}
	p.Inc()
	if p.N != 1 {
		t.Errorf("p.Inc() через указатель: %d", p.N)
	}
	s := struct{ C Counter }{}
	s.C.Inc()
	if s.C.N != 1 {
		t.Errorf("s.C.Inc() на поле: %d", s.C.N)
	}
}
