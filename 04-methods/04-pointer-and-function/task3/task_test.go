package task3

import "testing"

func TestNodeBasics(t *testing.T) {
	n := NewNode(42)
	if n == nil {
		t.Fatal("NewNode = nil")
	}
	if got := n.Value(); got != 42 {
		t.Errorf("Value = %d", got)
	}
	n.SetValue(100)
	if got := n.Value(); got != 100 {
		t.Errorf("после SetValue: %d", got)
	}
	if n.IsNil() {
		t.Error("IsNil = true для существующего узла")
	}
}

func TestNilReceiver(t *testing.T) {
	var n *Node // nil
	// вызовы методов на nil-ресивере — без паники
	if got := n.Value(); got != 0 {
		t.Errorf("nil.Value() = %d, want 0", got)
	}
	n.SetValue(5) // no-op, без паники
	if !n.IsNil() {
		t.Error("nil.IsNil() = false")
	}
}
