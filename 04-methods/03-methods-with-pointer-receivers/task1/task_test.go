package task1

import "testing"

func TestInc(t *testing.T) {
	c := Counter{}
	c.Inc()
	c.Inc()
	c.Inc()
	if got := c.Value(); got != 3 {
		t.Errorf("после трёх Inc: %d, want 3", got)
	}
}

func TestAdd(t *testing.T) {
	c := Counter{}
	c.Add(10)
	c.Add(-3)
	if got := c.Value(); got != 7 {
		t.Errorf("Value = %d, want 7", got)
	}
}

func TestReset(t *testing.T) {
	c := Counter{}
	c.Add(100)
	c.Reset()
	if got := c.Value(); got != 0 {
		t.Errorf("после Reset: %d", got)
	}
}

func TestPointerReceiverMutates(t *testing.T) {
	// метод с указательным ресивером меняет оригинал,
	// а не копию — ключевая проверка темы
	c := Counter{}
	c.Inc()
	if c.Value() != 1 {
		t.Error("Inc не изменил оригинал (ресивер-значение?)")
	}
}
