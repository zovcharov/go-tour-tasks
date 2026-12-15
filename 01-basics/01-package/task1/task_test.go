package task1_test

import (
	"testing"

	"gotour/01-basics/01-package/task1"
)

func TestHello(t *testing.T) {
	got := task1.Hello()
	want := "Hello, world!"
	if got != want {
		t.Errorf("Hello() = %q, want %q", got, want)
	}
}
