package task3

import "testing"

func TestMultipliers(t *testing.T) {
	fs := Multipliers()
	if len(fs) != 5 {
		t.Fatalf("len = %d, want 5", len(fs))
	}
	for i, f := range fs {
		if got := f(); got != i*10 {
			t.Errorf("fs[%d]() = %d, want %d", i, got, i*10)
		}
	}
	// повторные вызовы дают тот же результат (значение зафиксировано)
	for i, f := range fs {
		f()
		if got := f(); got != i*10 {
			t.Errorf("повторный fs[%d]() = %d", i, got)
		}
	}
}
