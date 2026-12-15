package task5

import "testing"

func TestDescribe(t *testing.T) {
	got := Describe()
	want := "x=1 y=hello z=true"
	if got != want {
		t.Errorf("Describe() = %q, want %q", got, want)
	}
}
