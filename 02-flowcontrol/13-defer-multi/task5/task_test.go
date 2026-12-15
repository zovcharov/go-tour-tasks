package task5

import "testing"

func TestTrace(t *testing.T) {
	got := Trace()
	want := "main:a>b><b<a"
	if got != want {
		t.Errorf("Trace() = %q, want %q", got, want)
	}
}
