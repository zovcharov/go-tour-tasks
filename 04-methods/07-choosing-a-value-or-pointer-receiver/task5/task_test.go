package task5

import (
	"reflect"
	"testing"
)

func TestLogger(t *testing.T) {
	l := NewLogger()
	if l.Count() != 0 || l.Last() != "" {
		t.Error("новый лог не пуст")
	}
	l.Log("first")
	l.Log("second")
	if l.Count() != 2 {
		t.Errorf("Count = %d", l.Count())
	}
	if l.Last() != "second" {
		t.Errorf("Last = %q", l.Last())
	}
	if !reflect.DeepEqual(l.All(), []string{"first", "second"}) {
		t.Errorf("All = %v", l.All())
	}
}

func TestNilLogger(t *testing.T) {
	var l *Logger // nil
	// ни один вызов не должен паниковать
	l.Log("test")
	if got := l.Count(); got != 0 {
		t.Errorf("nil.Count() = %d", got)
	}
	if got := l.Last(); got != "" {
		t.Errorf("nil.Last() = %q", got)
	}
	if got := l.All(); got != nil {
		t.Errorf("nil.All() = %v", got)
	}
}
