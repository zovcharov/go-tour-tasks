package task1

import "testing"

func TestDeferredOrder(t *testing.T) {
	got := DeferredOrder()
	want := "go:321"
	if got != want {
		t.Errorf("DeferredOrder() = %q, want %q", got, want)
	}
}
