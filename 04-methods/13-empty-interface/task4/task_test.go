package task4

import "testing"

func TestEventBus(t *testing.T) {
	b := NewEventBus()
	b.Emit("start")
	b.Emit(42)
	b.Emit("stop")

	if b.Count() != 3 {
		t.Errorf("Count = %d", b.Count())
	}
	events := b.Events()
	if len(events) != 3 || events[0] != "start" || events[1] != 42 {
		t.Errorf("Events = %v", events)
	}
}

func TestLastOfType(t *testing.T) {
	b := NewEventBus()
	b.Emit("a")
	b.Emit(1)
	b.Emit("b")
	b.Emit(2)

	if got := b.LastOfType("string"); got != "b" {
		t.Errorf("LastOfType(string) = %v", got)
	}
	if got := b.LastOfType("int"); got != 2 {
		t.Errorf("LastOfType(int) = %v", got)
	}
	if got := b.LastOfType("bool"); got != nil {
		t.Errorf("LastOfType(bool) = %v", got)
	}
}

func TestClear(t *testing.T) {
	b := NewEventBus()
	b.Emit(1)
	b.Clear()
	if b.Count() != 0 {
		t.Errorf("после Clear: %d", b.Count())
	}
	b.Emit(2)
	if b.Count() != 1 {
		t.Errorf("после Clear+Emit: %d", b.Count())
	}
}
