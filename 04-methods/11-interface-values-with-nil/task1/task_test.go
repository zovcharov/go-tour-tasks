package task1

import "testing"

func TestString(t *testing.T) {
	if got := NewSafeText("hi").String(); got != "hi" {
		t.Errorf("String = %q", got)
	}
	var nilText *SafeText
	if got := nilText.String(); got != "<nil>" {
		t.Errorf("nil.String() = %q", got)
	}
}

func TestJoin(t *testing.T) {
	var nilText *SafeText
	parts := []Stringer{
		NewSafeText("a"),
		nilText, // интерфейс с nil-указателем внутри
		NewSafeText("b"),
	}
	if got := Join(parts, "-"); got != "a-<nil>-b" {
		t.Errorf("Join = %q, want %q", got, "a-<nil>-b")
	}
	if got := Join(nil, "-"); got != "" {
		t.Errorf("Join(nil) = %q", got)
	}
}
