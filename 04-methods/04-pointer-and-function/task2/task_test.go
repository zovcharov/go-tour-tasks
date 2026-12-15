package task2

import "testing"

func TestConvert(t *testing.T) {
	cases := []struct{ rub, rate, want float64 }{
		{9000, 90, 100},
		{0, 90, 0},
		{450, 90, 5},
	}
	for _, c := range cases {
		if got := ConvertRubToUsd(c.rub, c.rate); got != c.want {
			t.Errorf("ConvertRubToUsd(%v, %v) = %v", c.rub, c.rate, got)
		}
	}
}

func TestWalletToUsd(t *testing.T) {
	w := Wallet{Rub: 9000}
	if got := w.ToUsd(90); got != 100 {
		t.Errorf("ToUsd = %v", got)
	}
	// согласованность функции и метода
	if w.ToUsd(90) != ConvertRubToUsd(w.Rub, 90) {
		t.Error("функция и метод расходятся")
	}
}

func TestSpend(t *testing.T) {
	w := Wallet{Rub: 1000}
	if !w.Spend(300) || w.Rub != 700 {
		t.Errorf("после Spend(300): %v", w.Rub)
	}
	if w.Spend(1000) {
		t.Error("Spend больше баланса прошёл")
	}
	if w.Rub != 700 {
		t.Errorf("баланс изменился при неудаче: %v", w.Rub)
	}
	if w.Spend(0) || w.Spend(-50) {
		t.Error("Spend(0/-50) прошёл")
	}
	if !w.Spend(700) || w.Rub != 0 {
		t.Error("Spend до нуля не сработал")
	}
}

func TestCanAfford(t *testing.T) {
	w := Wallet{Rub: 500}
	cases := []struct {
		amount float64
		want   bool
	}{
		{500, true},
		{499.99, true},
		{500.01, false},
		{0, true},
	}
	for _, c := range cases {
		if got := w.CanAfford(c.amount); got != c.want {
			t.Errorf("CanAfford(%v) = %v", c.amount, got)
		}
	}
}
