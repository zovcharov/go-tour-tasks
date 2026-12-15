package task2

import "testing"

func TestNewMoney(t *testing.T) {
	m := NewMoney(100, "RUB")
	if m.Amount() != 100 || m.Currency() != "RUB" {
		t.Errorf("Money = %d %s", m.Amount(), m.Currency())
	}
	neg := NewMoney(-50, "USD")
	if neg.Amount() != 0 {
		t.Errorf("отрицательная сумма: %d", neg.Amount())
	}
}

func TestAddSub(t *testing.T) {
	a := NewMoney(100, "RUB")
	b := NewMoney(50, "RUB")
	sum, ok := a.Add(b)
	if !ok || sum.Amount() != 150 {
		t.Errorf("Add = %d, %v", sum.Amount(), ok)
	}
	diff, ok := a.Sub(b)
	if !ok || diff.Amount() != 50 {
		t.Errorf("Sub = %d, %v", diff.Amount(), ok)
	}
	// разные валюты
	usd := NewMoney(10, "USD")
	if _, ok := a.Add(usd); ok {
		t.Error("Add разных валют = true")
	}
	if _, ok := a.Sub(usd); ok {
		t.Error("Sub разных валют = true")
	}
	// вычитание в минус — зажимаем в 0
	small := NewMoney(10, "RUB")
	d, ok := small.Sub(a)
	if !ok || d.Amount() != 0 {
		t.Errorf("Sub в минус = %d, %v", d.Amount(), ok)
	}
	// оригиналы не изменились
	if a.Amount() != 100 || b.Amount() != 50 {
		t.Error("методы изменили оригиналы")
	}
}

func TestMulIsZero(t *testing.T) {
	m := NewMoney(100, "RUB")
	if got := m.Mul(3); got.Amount() != 300 {
		t.Errorf("Mul(3) = %d", got.Amount())
	}
	if got := m.Mul(0); !got.IsZero() {
		t.Error("Mul(0) не ноль")
	}
	if m.IsZero() {
		t.Error("IsZero(100) = true")
	}
	if !NewMoney(0, "RUB").IsZero() {
		t.Error("IsZero(0) = false")
	}
}
