package task2

import "testing"

func TestCatalog(t *testing.T) {
	c := Catalog()
	if len(c) != 3 {
		t.Fatalf("len = %d, want 3", len(c))
	}
	if c["A1"].Name != "Keyboard" || c["A1"].Price != 2500 {
		t.Errorf("A1 = %+v", c["A1"])
	}
	if c["C3"].Price != 15000 {
		t.Errorf("C3 = %+v", c["C3"])
	}
}

func TestFindItem(t *testing.T) {
	c := Catalog()
	item, ok := FindItem(c, "B2")
	if !ok || item.Name != "Mouse" {
		t.Errorf("FindItem(B2) = (%+v, %v)", item, ok)
	}
	if _, ok := FindItem(c, "Z9"); ok {
		t.Error("FindItem(Z9) = true")
	}
}

func TestTotalPrice(t *testing.T) {
	c := Catalog()
	cases := []struct {
		skus []string
		want int
	}{
		{[]string{"A1", "B2"}, 3700},
		{[]string{"C3"}, 15000},
		{[]string{"A1", "A1"}, 5000}, // повторы считаются
		{[]string{"A1", "Z9"}, 2500}, // неизвестные пропускаются
		{nil, 0},
	}
	for _, c2 := range cases {
		if got := TotalPrice(c, c2.skus); got != c2.want {
			t.Errorf("TotalPrice(%v) = %d, want %d", c2.skus, got, c2.want)
		}
	}
}
