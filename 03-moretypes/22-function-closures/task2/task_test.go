package task2

import "testing"

func TestAccumulator(t *testing.T) {
	acc := Accumulator()
	steps := []struct{ arg, want int }{
		{5, 5},
		{3, 8},
		{2, 10},
		{-10, 0},
		{0, 0},
	}
	for i, s := range steps {
		if got := acc(s.arg); got != s.want {
			t.Errorf("шаг %d: acc(%d) = %d, want %d", i, s.arg, got, s.want)
		}
	}
}

func TestAverage(t *testing.T) {
	avg := Average()
	steps := []struct {
		arg  int
		want float64
	}{
		{10, 10},
		{20, 15},
		{30, 20},
		{0, 15},
	}
	for i, s := range steps {
		if got := avg(s.arg); got != s.want {
			t.Errorf("шаг %d: avg(%d) = %v, want %v", i, s.arg, got, s.want)
		}
	}
}

func TestMaxTracker(t *testing.T) {
	max := MaxTracker()
	steps := []struct{ arg, want int }{
		{3, 3},
		{1, 3},
		{7, 7},
		{2, 7},
		{-100, 7},
	}
	for i, s := range steps {
		if got := max(s.arg); got != s.want {
			t.Errorf("шаг %d: max(%d) = %d, want %d", i, s.arg, got, s.want)
		}
	}
	// отрицательные значения с самого начала
	max2 := MaxTracker()
	if got := max2(-5); got != -5 {
		t.Errorf("первый вызов с -5: %d", got)
	}
	if got := max2(-10); got != -5 {
		t.Errorf("max(-5, -10) = %d, want -5", got)
	}
}
