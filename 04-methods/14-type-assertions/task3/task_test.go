package task3

import "testing"

func TestAsMover(t *testing.T) {
	if m, ok := AsMover(Robot{}); !ok || m == nil {
		t.Error("AsMover(Robot) = false")
	}
	if _, ok := AsMover(Statue{}); ok {
		t.Error("AsMover(Statue) = true")
	}
	if _, ok := AsMover(42); ok {
		t.Error("AsMover(42) = true")
	}
	if _, ok := AsMover(nil); ok {
		t.Error("AsMover(nil) = true")
	}
}

func TestSpeakIfPossible(t *testing.T) {
	if got := SpeakIfPossible(Robot{}); got != "beep" {
		t.Errorf("Robot = %q", got)
	}
	if got := SpeakIfPossible(Statue{}); got != "..." {
		t.Errorf("Statue = %q", got)
	}
	if got := SpeakIfPossible(42); got != "silent" {
		t.Errorf("42 = %q", got)
	}
}

func TestBoth(t *testing.T) {
	if !Both(Robot{}) {
		t.Error("Both(Robot) = false")
	}
	if Both(Statue{}) {
		t.Error("Both(Statue) = true")
	}
	if Both(nil) {
		t.Error("Both(nil) = true")
	}
}
