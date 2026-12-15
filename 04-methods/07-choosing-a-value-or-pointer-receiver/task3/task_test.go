package task3

import "testing"

func TestProgress(t *testing.T) {
	p := NewProgress(4)
	if p.Total() != 4 || p.Done() != 0 || p.Percent() != 0 {
		t.Errorf("начало: done=%d total=%d pct=%d", p.Done(), p.Total(), p.Percent())
	}
	p.Step()
	if p.Done() != 1 || p.Percent() != 25 {
		t.Errorf("после Step: done=%d pct=%d", p.Done(), p.Percent())
	}
	p.StepN(2)
	if p.Done() != 3 || p.Percent() != 75 {
		t.Errorf("после StepN(2): done=%d pct=%d", p.Done(), p.Percent())
	}
	p.StepN(100) // зажать в total
	if p.Done() != 4 || !p.IsComplete() || p.Percent() != 100 {
		t.Errorf("после StepN(100): done=%d complete=%v", p.Done(), p.IsComplete())
	}
	p.Step() // уже полный — no-op
	if p.Done() != 4 {
		t.Errorf("Step после завершения: %d", p.Done())
	}
	p.Reset()
	if p.Done() != 0 || p.IsComplete() {
		t.Error("Reset не сработал")
	}
}

func TestNewProgressInvalid(t *testing.T) {
	p := NewProgress(0)
	if p.Total() != 1 {
		t.Errorf("total=0 -> %d, want 1", p.Total())
	}
	p = NewProgress(-10)
	if p.Total() != 1 {
		t.Errorf("total=-10 -> %d, want 1", p.Total())
	}
	p.Step()
	if !p.IsComplete() {
		t.Error("после Step должен быть complete")
	}
}

func TestStepNNegative(t *testing.T) {
	p := NewProgress(10)
	p.StepN(5)
	p.StepN(-3) // отрицательный n — игнорируем
	if p.Done() != 5 {
		t.Errorf("StepN(-3): done=%d", p.Done())
	}
}
