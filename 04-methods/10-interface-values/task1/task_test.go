package task1

import (
	"strings"
	"testing"
)

func TestCallString(t *testing.T) {
	if got := CallString(Name("alice")); got != "alice" {
		t.Errorf("CallString(Name) = %q", got)
	}
	if got := CallString(Number(42)); got != "42" {
		t.Errorf("CallString(Number) = %q", got)
	}
}

func TestTypeAndValue(t *testing.T) {
	got := TypeAndValue(Name("alice"))
	if !strings.Contains(got, "Name") || !strings.Contains(got, "alice") {
		t.Errorf("TypeAndValue = %q", got)
	}
	got = TypeAndValue(Number(7))
	if !strings.Contains(got, "Number") || !strings.Contains(got, "7") {
		t.Errorf("TypeAndValue = %q", got)
	}
}

func TestSameDynamicType(t *testing.T) {
	if !SameDynamicType(Name("a"), Name("b")) {
		t.Error("Name и Name — один тип")
	}
	if SameDynamicType(Name("a"), Number(1)) {
		t.Error("Name и Number — разные типы")
	}
	if !SameDynamicType(Number(1), Number(2)) {
		t.Error("Number и Number — один тип")
	}
}
