package task5

import "testing"

func TestStaticPrices(t *testing.T) {
	p := StaticPrices{"a": 100, "b": 200}
	if price, ok := p.Price("a"); !ok || price != 100 {
		t.Errorf("Price(a) = (%d, %v)", price, ok)
	}
	if _, ok := p.Price("z"); ok {
		t.Error("Price(z) = true")
	}
}

func TestDiscountPrices(t *testing.T) {
	d := DiscountPrices{Base: StaticPrices{"a": 100}, Pct: 10}
	if price, ok := d.Price("a"); !ok || price != 90 {
		t.Errorf("Price(a) со скидкой = (%d, %v)", price, ok)
	}
	if _, ok := d.Price("z"); ok {
		t.Error("Price(z) = true")
	}
}

func TestTotalWithDifferentSources(t *testing.T) {
	static := StaticPrices{"a": 100, "b": 200}
	skus := []string{"a", "b", "unknown"}
	if got := Total(static, skus); got != 300 {
		t.Errorf("Total(static) = %d, want 300", got)
	}
	discount := DiscountPrices{Base: static, Pct: 50}
	if got := Total(discount, skus); got != 150 {
		t.Errorf("Total(discount) = %d, want 150", got)
	}
	if got := Total(static, nil); got != 0 {
		t.Errorf("Total(nil skus) = %d", got)
	}
}
