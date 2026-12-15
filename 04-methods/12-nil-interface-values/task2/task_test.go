package task2

import "testing"

func TestDiagnose(t *testing.T) {
	var nilInterface Valuer
	if got := Diagnose(nilInterface); got != "nil interface" {
		t.Errorf("Diagnose(nil) = %q", got)
	}
	var nilBox *Box
	var typedNil Valuer = nilBox
	if got := Diagnose(typedNil); got != "typed nil" {
		t.Errorf("Diagnose(typed nil) = %q", got)
	}
	if got := Diagnose(NewBox(5)); got != "ok" {
		t.Errorf("Diagnose(value) = %q", got)
	}
}

func TestDescribe(t *testing.T) {
	if got := Describe(nil); got != "nothing" {
		t.Errorf("Describe(nil) = %q", got)
	}
	var nilBox *Box
	if got := Describe(nilBox); got != "typed nil box" {
		t.Errorf("Describe(typed nil) = %q", got)
	}
	if got := Describe(NewBox(42)); got != "box with 42" {
		t.Errorf("Describe(box) = %q", got)
	}
}
