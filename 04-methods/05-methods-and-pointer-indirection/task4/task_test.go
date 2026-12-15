package task4

import "testing"

func TestDiscount(t *testing.T) {
	i := Item{Price: 1000}
	i.Discount(10)
	if i.Price != 900 {
		t.Errorf("после Discount(10): %d", i.Price)
	}
	i.Discount(50)
	if i.Price != 450 {
		t.Errorf("после Discount(50): %d", i.Price)
	}
	i.Discount(0)
	if i.Price != 450 {
		t.Errorf("Discount(0): %d", i.Price)
	}
	i.Discount(100)
	if i.Price != 0 {
		t.Errorf("Discount(100): %d", i.Price)
	}
}

func TestApplyDiscounts(t *testing.T) {
	items := []Item{{100}, {200}, {300}}
	ApplyDiscounts(items, 50)
	want := []Item{{50}, {100}, {150}}
	for i := range items {
		if items[i] != want[i] {
			t.Errorf("items[%d] = %v, want %v", i, items[i], want[i])
		}
	}
	if got := TotalPrice(items); got != 300 {
		t.Errorf("TotalPrice = %d", got)
	}
	ApplyDiscounts(nil, 10) // без паники
}

func TestMostExpensive(t *testing.T) {
	cases := []struct {
		items []Item
		want  int
	}{
		{[]Item{{100}, {300}, {200}}, 1},
		{[]Item{{50}}, 0},
		{nil, -1},
		{[]Item{}, -1},
		{[]Item{{10}, {10}}, 0}, // первая при равенстве
	}
	for _, c := range cases {
		if got := MostExpensive(c.items); got != c.want {
			t.Errorf("MostExpensive(%v) = %d, want %d", c.items, got, c.want)
		}
	}
}
