package task1

import "testing"

func TestBadAdd(t *testing.T) {
	b := Bag{}
	b.BadAdd(1)
	if len(b.Items) != 0 {
		t.Errorf("BadAdd изменил оригинал: %v", b.Items)
	}
}

func TestGoodAdd(t *testing.T) {
	b := Bag{}
	b.GoodAdd(1)
	b.GoodAdd(2)
	if len(b.Items) != 2 || b.Items[0] != 1 || b.Items[1] != 2 {
		t.Errorf("после GoodAdd: %v", b.Items)
	}
}

func TestDemos(t *testing.T) {
	if got := DemoBad(); got != 0 {
		t.Errorf("DemoBad = %d, want 0", got)
	}
	if got := DemoGood(); got != 1 {
		t.Errorf("DemoGood = %d, want 1", got)
	}
}
