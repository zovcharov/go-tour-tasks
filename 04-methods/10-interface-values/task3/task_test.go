package task3

import "testing"

func TestListOps(t *testing.T) {
	l := NewList(1, 2, 3, 4)
	if got := l.SumList(); got != 10 {
		t.Errorf("SumList = %d", got)
	}
	if got := l.Len(); got != 4 {
		t.Errorf("Len = %d", got)
	}
	if got := l.Val(); got != 1 {
		t.Errorf("Val = %d", got)
	}
}

func TestNilList(t *testing.T) {
	var l *Node
	if got := l.SumList(); got != 0 {
		t.Errorf("nil.SumList() = %d", got)
	}
	if got := l.Len(); got != 0 {
		t.Errorf("nil.Len() = %d", got)
	}
	if got := l.Val(); got != 0 {
		t.Errorf("nil.Val() = %d", got)
	}
	if got := NewList(); got.Len() != 0 {
		t.Errorf("NewList().Len() = %d", got.Len())
	}
}

func TestInterfaceWithNil(t *testing.T) {
	// интерфейс с nil-указателем: вызов метода не паникует
	var l *Node
	var i interface{ SumList() int } = l
	if i == nil {
		t.Error("интерфейс с nil-указателем не должен быть nil")
	}
	if got := i.SumList(); got != 0 {
		t.Errorf("SumList через интерфейс = %d", got)
	}
}
