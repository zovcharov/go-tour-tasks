package task1

import "testing"

func TestSafeSpeak(t *testing.T) {
	if got, ok := SafeSpeak(Dog{}); !ok || got != "Woof!" {
		t.Errorf("SafeSpeak(Dog) = (%q, %v)", got, ok)
	}
	var nilSpeaker Speaker
	if got, ok := SafeSpeak(nilSpeaker); ok || got != "" {
		t.Errorf("SafeSpeak(nil) = (%q, %v)", got, ok)
	}
}

func TestSpeakOr(t *testing.T) {
	if got := SpeakOr(Dog{}, "default"); got != "Woof!" {
		t.Errorf("SpeakOr(Dog) = %q", got)
	}
	if got := SpeakOr(nil, "default"); got != "default" {
		t.Errorf("SpeakOr(nil) = %q", got)
	}
}

func TestIsNil(t *testing.T) {
	if !IsNil(nil) {
		t.Error("IsNil(nil) = false")
	}
	var s Speaker
	if !IsNil(s) {
		t.Error("IsNil(zero) = false")
	}
	if IsNil(Dog{}) {
		t.Error("IsNil(Dog) = true")
	}
}
