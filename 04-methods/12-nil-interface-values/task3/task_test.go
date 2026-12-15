package task3

import "testing"

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(Greeter{})

	p := r.Find("greeter")
	if p == nil {
		t.Fatal("Find(greeter) = nil")
	}
	if p.Name() != "greeter" || p.Run() != "hello!" {
		t.Errorf("plugin = %q %q", p.Name(), p.Run())
	}

	// не найден — чистый nil-интерфейс
	missing := r.Find("nope")
	if missing != nil {
		t.Error("Find(nope) != nil — должен быть чистый nil-интерфейс")
	}
}

func TestRunIfFound(t *testing.T) {
	r := NewRegistry()
	r.Register(Greeter{})
	if got := RunIfFound(r, "greeter"); got != "hello!" {
		t.Errorf("RunIfFound = %q", got)
	}
	if got := RunIfFound(r, "nope"); got != "not found" {
		t.Errorf("RunIfFound(nope) = %q", got)
	}
}
