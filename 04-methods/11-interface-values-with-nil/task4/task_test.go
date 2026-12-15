package task4

import "testing"

func TestHandlers(t *testing.T) {
	if got := Process(HandlerFor("upper"), "hello"); got != "HELLO" {
		t.Errorf("upper = %q", got)
	}
	if got := Process(HandlerFor("lower"), "HeLLo"); got != "hello" {
		t.Errorf("lower = %q", got)
	}
}

func TestUnknownKind(t *testing.T) {
	h := HandlerFor("unknown")
	// это интерфейс с nil-указателем внутри, а не nil-интерфейс
	if h == nil {
		t.Error("HandlerFor(unknown) вернул nil-интерфейс")
	}
	// вызов метода на nil-указателе безопасен: верхний регистр не применился
	if got := h.Handle("hello"); got != "hello" {
		t.Errorf("nil handler.Handle = %q, want исходная строка", got)
	}
}

func TestProcessNilInterface(t *testing.T) {
	// nil-интерфейс — возвращаем input без изменений
	if got := Process(nil, "test"); got != "test" {
		t.Errorf("Process(nil) = %q", got)
	}
}
