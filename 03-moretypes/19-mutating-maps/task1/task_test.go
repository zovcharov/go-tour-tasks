package task1

import "testing"

func TestEventCounter(t *testing.T) {
	m := NewEventCounter()
	if m == nil {
		t.Fatal("NewEventCounter = nil")
	}
	Record(m, "click")
	Record(m, "click")
	Record(m, "view")
	RecordN(m, "view", 10)

	if Count(m, "click") != 2 {
		t.Errorf("click = %d, want 2", Count(m, "click"))
	}
	if Count(m, "view") != 11 {
		t.Errorf("view = %d, want 11", Count(m, "view"))
	}
	if Count(m, "unknown") != 0 {
		t.Errorf("unknown = %d, want 0", Count(m, "unknown"))
	}
	if Total(m) != 13 {
		t.Errorf("Total = %d, want 13", Total(m))
	}
}

func TestNilSafety(t *testing.T) {
	Record(nil, "x")
	RecordN(nil, "x", 5)
	if Count(nil, "x") != 0 {
		t.Error("Count(nil) != 0")
	}
	if Total(nil) != 0 {
		t.Error("Total(nil) != 0")
	}
}
